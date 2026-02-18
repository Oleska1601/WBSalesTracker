// API запросы с проверкой статусов
const api = {
    // GET /items
    async getItems(params) {
        const queryString = params.toString();
        const response = await fetch(`${CONFIG.API_BASE}/items?${queryString}`);
        const data = await response.json();
        
        if (response.status === 200) return data;
        if (response.status === 400) throw new Error(data.error || 'Ошибка валидации');
        if (response.status === 500) throw new Error(data.error || 'Ошибка сервера');
        throw new Error(data.error || 'Ошибка загрузки');
    },

    // GET /items/{id}
    async getItem(id) {
        const response = await fetch(`${CONFIG.API_BASE}/items/${id}`);
        const data = await response.json();
        
        if (response.status === 200) return data;
        if (response.status === 400) throw new Error(data.error || 'Ошибка валидации');
        if (response.status === 404) throw new Error(data.error || 'Операция не найдена');
        if (response.status === 500) throw new Error(data.error || 'Ошибка сервера');
        throw new Error(data.error || 'Ошибка загрузки');
    },

    // POST /items
    async createItem(data) {
        const response = await fetch(`${CONFIG.API_BASE}/items`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        const responseData = await response.json();
        
        if (response.status === 201) return responseData;
        if (response.status === 400) throw new Error(responseData.error || 'Ошибка валидации');
        if (response.status === 500) throw new Error(responseData.error || 'Ошибка сервера');
        throw new Error(responseData.error || 'Ошибка создания');
    },

    // PUT /items/{id}
    async updateItem(id, data) {
        const response = await fetch(`${CONFIG.API_BASE}/items/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        // для 200 ответ пустой
        if (response.status === 200) return response;
        
        const responseData = await response.json();
        if (response.status === 400) throw new Error(responseData.error || 'Ошибка валидации');
        if (response.status === 404) throw new Error(responseData.error || 'Операция не найдена');
        if (response.status === 500) throw new Error(responseData.error || 'Ошибка сервера');
        throw new Error(responseData.error || 'Ошибка обновления');
    },

    // DELETE /items/{id}
    async deleteItem(id) {
        const response = await fetch(`${CONFIG.API_BASE}/items/${id}`, {
            method: 'DELETE'
        });
        
        // для 200 ответ пустой
        if (response.status === 200) return response;
        
        const responseData = await response.json();
        if (response.status === 400) throw new Error(responseData.error || 'Ошибка валидации');
        if (response.status === 404) throw new Error(responseData.error || 'Операция не найдена');
        if (response.status === 500) throw new Error(responseData.error || 'Ошибка сервера');
        throw new Error(responseData.error || 'Ошибка удаления');
    }
};