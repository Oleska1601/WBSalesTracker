// отображение
const items = {
    data: [],
    total: 0,

    // загрузка операции
    async load() {
        try {
            const params = filters.toParams();
            const data = await api.getItems(params);
            
            this.data = data.items || [];
            this.total = data.total || this.data.length;
            
            this.render();
            pagination.update();
        } catch (error) {
            console.error('Ошибка:', error);
            this.showError('Ошибка загрузки данных');
        }
    },

    // отрисовка таблицы
    render() {
        const tbody = document.getElementById('itemsTableBody');
        
        if (this.data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="7">Нет операций</td></tr>';
            return;
        }

        tbody.innerHTML = this.data.map(item => {
            const date = new Date(item.date).toLocaleString('ru-RU');
            
            return `
                <tr>
                    <td>${item.id}</td>
                    <td>${item.amount.toFixed(2)} ₽</td>
                    <td>${item.description || '-'}</td>
                    <td>${date}</td>
                    <td>${CONFIG.TYPES[item.type] || item.type}</td>
                    <td>${CONFIG.CATEGORIES[item.category] || item.category}</td>
                    <td class="actions">
                        <button onclick="items.edit(${item.id})">Редактировать</button>
                        <button onclick="items.delete(${item.id})">Удалить</button>
                    </td>
                </tr>
            `;
        }).join('');
    },

    // редактировать
    async edit(id) {
        try {
            const item = await api.getItem(id);
            modal.openEdit(item);
        } catch (error) {
            console.error('Ошибка:', error);
            alert(error);
        }
    },

    // удалить
    async delete(id) {
        if (!confirm('Удалить операцию?')) return;
        
        try {
            await api.deleteItem(id);
            await this.load();
        } catch (error) {
            console.error('Ошибка:', error);
            alert(error);
        }
    },

    showError(message) {
        document.getElementById('itemsTableBody').innerHTML = 
            `<tr><td colspan="7">${message}</td></tr>`;
    }
};