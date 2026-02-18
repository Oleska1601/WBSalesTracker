// фильтрация
const filters = {
    current: {
        amount_min: null,
        amount_max: null,
        description: null,
        date_after: null,
        date_before: null,
        type: null,
        category: null,
        sort_by: 'id',
        sort_order: 'asc',
        limit: 10,
        offset: 0
    },

    getFromForm() {
        const dateAfter = document.getElementById('dateAfter').value;
        const dateBefore = document.getElementById('dateBefore').value;

        return {
            amount_min: document.getElementById('amountMin').value || null,
            amount_max: document.getElementById('amountMax').value || null,
            description: document.getElementById('description').value || null,
            date_after: dateAfter ? `${dateAfter}T00:00:00Z` : null,
            date_before: dateBefore ? `${dateBefore}T00:00:00Z` : null,
            type: document.getElementById('type').value || null,
            category: document.getElementById('category').value || null,
            sort_by: document.getElementById('sortBy').value,
            sort_order: document.getElementById('sortOrder').value,
            limit: parseInt(document.getElementById('limit').value) || 10,
            offset: parseInt(document.getElementById('offset').value) || 0,
        };
    },

    // применить фильтры
    apply() {
        this.current = this.getFromForm();
        document.getElementById('offset').value = 0;
        items.load();
    },

    // сбросить фильтры
    reset() {
        document.getElementById('amountMin').value = '';
        document.getElementById('amountMax').value = '';
        document.getElementById('description').value = '';
        document.getElementById('dateAfter').value = '';
        document.getElementById('dateBefore').value = '';
        document.getElementById('type').value = '';
        document.getElementById('category').value = '';
        document.getElementById('sortBy').value = 'id';
        document.getElementById('sortOrder').value = 'asc';
        document.getElementById('limit').value = '10';
        document.getElementById('offset').value = '0';
        
        this.apply();
    },

    // обновить сортировку
    sort(field) {
        if (this.current.sort_by === field) {
            this.current.sort_order = this.current.sort_order === 'asc' ? 'desc' : 'asc';
        } else {
            this.current.sort_by = field;
            this.current.sort_order = 'asc';
        }
        
        document.getElementById('sortBy').value = this.current.sort_by;
        document.getElementById('sortOrder').value = this.current.sort_order;
        
        items.load();
    },

    // получить URL параметры
    toParams() {
        const params = new URLSearchParams();
        Object.entries(this.current).forEach(([key, value]) => {
            if (value !== null && value !== '') {
                params.append(key, value);
            }
        });
        return params;
    }
};

// глобальная функция для сортировки
function sort(field) {
    filters.sort(field);
}