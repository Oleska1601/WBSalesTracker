// модальное окно
const modal = {
    element: document.getElementById('itemModal'),

    // закрыть модалку
    close() {
        this.element.style.display = 'none';
    },

    // создание
    openCreate() {
        document.getElementById('modalTitle').textContent = 'Создание операции';
        document.getElementById('formId').value = '';
        document.getElementById('formAmount').value = '';
        document.getElementById('formDescription').value = '';
        
        const today = new Date().toISOString().split('T')[0];
        document.getElementById('formDate').setAttribute('max', today);
        document.getElementById('formDate').value = today;
        
        document.getElementById('formType').value = 'income';
        document.getElementById('formCategory').value = 'electronics';
        
        this.element.style.display = 'block';
    },

    // редактирование
    openEdit(item) {
        document.getElementById('modalTitle').textContent = 'Редактирование';
        document.getElementById('formId').value = item.id;
        document.getElementById('formAmount').value = item.amount;
        document.getElementById('formDescription').value = item.description || '';
        
        const today = new Date().toISOString().split('T')[0];
        document.getElementById('formDate').setAttribute('max', today);
        
        const itemDate = new Date(item.date).toISOString().split('T')[0];
        document.getElementById('formDate').value = itemDate;
        
        document.getElementById('formType').value = item.type;
        document.getElementById('formCategory').value = item.category;
        
        this.element.style.display = 'block';
    },

    async save(event) {
        event.preventDefault();
        
        const id = document.getElementById('formId').value;
        const dateValue = document.getElementById('formDate').value;
        const data = {
            amount: parseFloat(document.getElementById('formAmount').value),
            description: document.getElementById('formDescription').value || null,
            date: dateValue ? `${dateValue}T00:00:00Z` : null,
            type: document.getElementById('formType').value,
            category: document.getElementById('formCategory').value
        };

        try {
            if (id) {
                // обновление
                await api.updateItem(id, data);
            } else {
                // создание
                await api.createItem(data);
            }

            this.close();
            await items.load();
        } catch (error) {
            console.error('Ошибка:', error);
            alert(error);
        }
    }
};