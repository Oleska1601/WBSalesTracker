// пагинация
const pagination = {
    // пред страница
    prevPage() {
        const newOffset = filters.current.offset - filters.current.limit;
        if (newOffset < 0) return;
        
        filters.current.offset = newOffset;
        document.getElementById('offset').value = newOffset;
        items.load();
    },

    // след страница
    nextPage() {
        const newOffset = filters.current.offset + filters.current.limit;
        if (items.total && newOffset >= items.total) return;
        
        filters.current.offset = newOffset;
        document.getElementById('offset').value = newOffset;
        items.load();
    },

    //обновление инфо о странице
    update() {
        const currentPage = Math.floor(filters.current.offset / filters.current.limit) + 1;
        const totalPages = Math.ceil(items.total / filters.current.limit);
        document.getElementById('pageInfo').textContent = 
            `Страница ${currentPage} из ${totalPages || 1}`;
    }
};