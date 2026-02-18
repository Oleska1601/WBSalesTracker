const analytics = {
    currentGroupBy: null,
    async load(event) {
        event.preventDefault(); 

        const fromDate = document.getElementById('fromDate').value;
        const toDate = document.getElementById('toDate').value;
        const groupBy = document.getElementById('groupBy').value;

        try {
            this.currentGroupBy = groupBy;

            const params = new URLSearchParams({
                from: `${fromDate}T00:00:00Z`,
                to: `${toDate}T00:00:00Z`
            });

            if (groupBy) {
                params.append('group_by', groupBy);
            }

            const response = await fetch(`${CONFIG.API_BASE}/analytics?${params}`);
            
            if (!response.ok) {
            const error = await response.json();
    
            switch (response.status) {
                case 400:
                    throw new Error(error.error || 'Ошибка валидации');
                case 500:
                    throw new Error(error.error || 'Ошибка сервера');
                default:
                    throw new Error(error.error || 'Ошибка загрузки аналитики');
            }
        }

        const data = await response.json();
        this.render(data);

        } catch (error) {
            console.error('Ошибка:', error);
            alert(error.message);
        }
    },

    render(data) {
        const summaryContainer = document.getElementById('summaryContainer');
        const groupedContainer = document.getElementById('groupedContainer');

        const hasGrouping = Array.isArray(data) && 
                   data.length > 0 && 
                   data[0].group_by_col_value !== "" && 
                   data[0].group_by_col_value !== undefined;

        if (!hasGrouping) {
        
            summaryContainer.style.display = 'block';
            groupedContainer.style.display = 'none';
            
            const item = data[0] || {}; 
    
    document.getElementById('totalSum').textContent = item.sum ? `${item.sum} ₽` : '0 ₽';
    document.getElementById('totalAvg').textContent = item.avg ? `${item.avg} ₽` : '0 ₽';
    document.getElementById('totalCount').textContent = item.count || 0;
    document.getElementById('totalMedian').textContent = item.median ? `${item.median} ₽` : '0 ₽';
    document.getElementById('totalPercentile').textContent = item.percentile90 ? `${item.percentile90} ₽` : '0 ₽';
            
        } else {
       
            summaryContainer.style.display = 'none';
            groupedContainer.style.display = 'block';
            
            const tbody = document.getElementById('analyticsTableBody');
            
            if (!data || data.length === 0) {
                tbody.innerHTML = '<tr><td colspan="6">Нет данных</td></tr>';
                return;
            }

        
            let groupDisplayName = 'Группа';
            switch(this.currentGroupBy) {
                case 'category':
                    groupDisplayName = 'Категория';
                    break;
                case 'type':
                    groupDisplayName = 'Тип';
                    break;
                case 'day':
                    groupDisplayName = 'День';
                    break;
                case 'week':
                    groupDisplayName = 'Неделя';
                    break;
                case 'month':
                    groupDisplayName = 'Месяц';
                    break;
                case 'year':
                    groupDisplayName = 'Год';
                    break;
            }

            const headerRow = document.querySelector('#groupedContainer thead tr');
            if (headerRow) {
                headerRow.innerHTML = `
                    <th>${groupDisplayName}</th>
                    <th>Сумма</th>
                    <th>Среднее</th>
                    <th>Количество</th>
                    <th>Медиана</th>
                    <th>90-й перцентиль</th>
                `;
            }

            tbody.innerHTML = data.map(item => {
                let groupValue = item.group_by_col_value;
                
                if (this.currentGroupBy === 'day' && groupValue) {
                    const date = new Date(groupValue);
                    groupValue = date.toLocaleDateString('ru-RU');
                } else if (this.currentGroupBy === 'type') {
                    groupValue = CONFIG.TYPES[groupValue] || groupValue;
                } else if (this.currentGroupBy === 'category') {
                    groupValue = CONFIG.CATEGORIES[groupValue] || groupValue;
                }

                return `
                    <tr>
                        <td>${groupValue || 'Без группы'}</td>
                        <td>${item.sum?.toFixed(2) || 0} ₽</td>
                        <td>${item.avg?.toFixed(2) || 0} ₽</td>
                        <td>${item.count || 0}</td>
                        <td>${item.median?.toFixed(2) || 0} ₽</td>
                        <td>${item.percentile90?.toFixed(2) || 0} ₽</td>
                    </tr>
                `;
            }).join('');
        }
    },

    async exportCSV() {
    const fromDate = document.getElementById('fromDate').value;
    const toDate = document.getElementById('toDate').value;

   
    if (!fromDate || !toDate) {
         alert('Заполните даты с и по');
         return;
    }

    try {
        const params = new URLSearchParams({
            from: `${fromDate}T00:00:00Z`,
            to: `${toDate}T00:00:00Z`
        });

        const response = await fetch(`${CONFIG.API_BASE}/items/export?${params}`);
        
        if (!response.ok) {
            const error = await response.json();
            
            switch (response.status) {
                case 400:
                    throw new Error(error.error || 'Ошибка валидации');
                case 500:
                    throw new Error(error.error || 'Ошибка сервера');
                default:
                    throw new Error(error.error || 'Ошибка при экспорте');
            }
        }

        const blob = await response.blob();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'items_export.csv';
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
        
    } catch (error) {
        console.error('Ошибка:', error);
        alert(error.message || 'Ошибка при экспорте CSV');
    }
}
};



