package v1

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Oleska1601/WBSalesTracker/internal/controller/api/v1/request"
	"github.com/Oleska1601/WBSalesTracker/internal/controller/api/v1/response"
	"github.com/Oleska1601/WBSalesTracker/internal/errs"
	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/zlog"
)

const (
	itemsGroupURI = "/items"
)

const (
	getItemsURI       = ""
	getItemByIDURI    = "/:id"
	createItemURI     = ""
	updateItemURI     = "/:id"
	deleteItemURI     = "/:id"
	getItemsExportURI = "/export"
)

func (v1 *APIV1) registerItemHandlers(group *gin.RouterGroup) {
	itemsGroup := group.Group(itemsGroupURI)
	itemsGroup.GET(getItemsURI, v1.listItems)
	itemsGroup.GET(getItemByIDURI, v1.getItemByID)
	itemsGroup.POST(createItemURI, v1.createItem)
	itemsGroup.PUT(updateItemURI, v1.updateItem)
	itemsGroup.DELETE(deleteItemURI, v1.deleteItem)
	itemsGroup.GET(getItemsExportURI, v1.listItemsExport)
}

// @Summary	Получение списка операций
// @Description	Получение списка всех операций с возможностью фильтрации
// @Tags ITEMS API
// @Produce	json
// @Param amount_min query number false "Фильтр по минимальной сумме"
// @Param amount_max query number false "Фильтр по максимальной сумме"
// @Param description query string false "Фильтр по описанию (частичное совпадение)"
// @Param date_after query string false "Фильтр по дате начала (RFC3339)"
// @Param date_before query string false "Фильтр по дате окончания (RFC3339)"
// @Param type query string false "Фильтр по типу" Enums(income, expense)
// @Param category query string false "Фильтр по категории" Enums(electronics, clothes, books, home, sports)
// @Param sort_by query string false "Сортировка по указанному параметру" Enums(id, amount, date, type, category) default(id)
// @Param sort_order query string false "Направление сортировки" Enums(asc, desc) default(asc)
// @Param limit query integer false "Количество записей на странице"
// @Param offset query integer false "Смещение относительно начала"
// @Success	200	{object} models.ListItems
// @Failure	400 {object} map[string]string	"Ошибка валидации"
// @Failure	500 {object} map[string]string	"Ошибка сервера"
// @Router /api/v1/items [get]
func (v1 *APIV1) listItems(c *gin.Context) {
	ctx := c.Request.Context()
	var req request.ListItemsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "listItems c.ShouldBindQuery").
			Msg("impossible to get list items")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get list items"})
		return
	}

	if err := validate.StructCtx(ctx, req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "listItems validate.StructCtx").
			Msg("impossible to get list items: validator error")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get list items: validator error"})
		return
	}

	filter := req.ToModel()
	listItems, err := v1.service.ListItems(ctx, filter)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "listItems v1.service.ListItems").
			Msg("failed to get list items")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get list items"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusOK).
		Str("path", "listItems").
		Msg("get list items successful")
	c.JSON(http.StatusOK, listItems)
}

// @Summary	Получение данных операции
// @Description	Получение данных конкретной операции
// @Tags ITEMS API
// @Produce	json
// @Param id path integer true "ID операции"
// @Success	200	{object} models.Item
// @Failure	400	{object} map[string]string "Ошибка валидации"
// @Failure	404	{object} map[string]string "Операция не найдена"
// @Failure	500	{object} map[string]string "Ошибка сервера"
// @Router	/api/v1/items/{id} [get]
func (v1 *APIV1) getItemByID(c *gin.Context) {
	ctx := c.Request.Context()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "getItemByID strconv.Atoi").
			Msg("impossible to get item by id")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get item by id"})
		return
	}

	item, err := v1.service.GetItemByID(ctx, id)
	if err != nil {
		if errors.Is(err, errs.NotFoundError) {
			zlog.Logger.Error().
				Err(err).
				Int("status", http.StatusNotFound).
				Str("path", "getItemByID v1.service.getItemByID").
				Int("id", id).
				Msg("failed to get item by id: not found error")
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("failed to get item by id: %v", err.Error())})
			return
		}

		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "getItemByID v1.service.GetItemByID").
			Int("id", id).
			Msg("failed to get item by id")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get item by id"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusOK).
		Str("path", "getItemByID").
		Int("id", id).
		Msg("get item by id successful")
	c.JSON(http.StatusOK, item)
}

// @Summary Создание операции
// @Description	Создание новой операции
// @Tags ITEMS API
// @Accept json
// @Produce	json
// @Param request body request.CreateItemRequest true "Данные для создания операции"
// @Success	201	{object} response.CreateItemResponse
// @Failure	400	{object} map[string]string "Ошибка валидации"
// @Failure	500	{object} map[string]string "Ошибка сервера"
// @Router /api/v1/items [post]
func (v1 *APIV1) createItem(c *gin.Context) {
	ctx := c.Request.Context()
	var req request.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "createItem c.ShouldBindJSON").
			Msg("impossible to create item")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to create item"})
		return
	}

	if err := validate.StructCtx(ctx, req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "createItem validate.StructCtx").
			Msg("impossible to create item: validator error")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to create item: validator error"})
		return
	}

	item, err := req.ToModel()
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "createItem req.ToModel").
			Msg("impossible to create item")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("impossible to create item: %v", err.Error())})
		return
	}

	id, err := v1.service.CreateItem(ctx, item)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "createItem v1.service.CreateItem").
			Msg("failed to create item")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create item"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusCreated).
		Str("path", "createItem").
		Int("id", id).
		Msg("create item successful")
	c.JSON(http.StatusCreated, response.ToCreateItemResponse(id))
}

// @Summary Обновление операции
// @Description	Обновление существующей операции
// @Tags ITEMS API
// @Accept json
// @Produce	json
// @Param id path integer true "ID операции"
// @Param request body request.UpdateItemRequest true "Данные для обновления операции"
// @Success	200
// @Failure	400	{object} map[string]string "Ошибка валидации"
// @Failure	404	{object} map[string]string "Операция не существует"
// @Failure	500	{object} map[string]string "Ошибка сервера"
// @Router /api/v1/items/{id} [put]
func (v1 *APIV1) updateItem(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "updateItem strconv.Atoi").
			Msg("impossible to update item")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to update item"})
		return
	}

	var req request.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "updateItem c.ShouldBindJSON").
			Int("id", id).
			Msg("impossible to update item")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to update item"})
		return
	}

	if err := validate.StructCtx(ctx, req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "updateItem validate.StructCtx").
			Msg("impossible to update item: validator error")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to update item: validator error"})
		return
	}

	item, err := req.ToModel(id)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "updateItem req.ToModel").
			Int("id", id).
			Msg("impossible to update item")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("impossible to update item: %v", err.Error())})
		return
	}

	if err := v1.service.UpdateItem(ctx, item); err != nil {
		if errors.Is(err, errs.NotFoundError) {
			zlog.Logger.Error().
				Err(err).
				Int("status", http.StatusNotFound).
				Str("path", "updateItem v1.service.UpdateItem").
				Int("id", id).
				Msg("failed to update item: not found error")
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("failed to update item: %v", err.Error())})
			return
		}

		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "updateItem v1.service.UpdateItem").
			Int("id", id).
			Msg("failed to update item")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update item"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusOK).
		Str("path", "updateItem").
		Int("id", id).
		Msg("update item successful")
	c.Status(http.StatusOK)
}

// @Summary Удаление операции
// @Description	Удаление существующей операции
// @Tags ITEMS API
// @Produce	json
// @Param id path integer true "ID операции"
// @Success	200
// @Failure	400	{object} map[string]string "Ошибка валидации"
// @Failure	404	{object} map[string]string "Операция не существует"
// @Failure	500	{object} map[string]string "Ошибка сервера"
// @Router /api/v1/items/{id} [delete]
func (v1 *APIV1) deleteItem(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "deleteItem strconv.Atoi").
			Msg("impossible to delete item")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to delete item"})
		return
	}

	if err := v1.service.DeleteItem(ctx, id); err != nil {
		if errors.Is(err, errs.NotFoundError) {
			zlog.Logger.Error().
				Err(err).
				Int("status", http.StatusNotFound).
				Str("path", "deleteItem v1.service.DeleteItem").
				Int("id", id).
				Msg("failed to delete item: not found error")
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("failed to delete item: %v", err.Error())})
			return
		}

		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "deleteItem v1.service.DeleteItem").
			Int("id", id).
			Msg("failed to delete item")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete item"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusOK).
		Str("path", "deleteItem").
		Int("id", id).
		Msg("delete item successful")
	c.Status(http.StatusOK)
}

// @Summary	Получение экспорта списка операций
// @Description	Получение экспорта списка операций в формате CSV
// @Tags ITEMS API
// @Produce	text/csv
// @Param from query string true "Фильтр по дате начала (RFC3339)"
// @Param to query string true "Фильтр по дате окончания (RFC3339)"
// @Success	200
// @Failure	400 {object} map[string]string	"Ошибка валидации"
// @Failure	500 {object} map[string]string	"Ошибка сервера"
// @Router /api/v1/items/export [get]
func (v1 *APIV1) listItemsExport(c *gin.Context) {
	ctx := c.Request.Context()
	var req request.ListItemsExportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "listItemsExport c.ShouldBindQuery").
			Msg("impossible to get list items export")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get list items export"})
		return
	}

	if err := validate.StructCtx(ctx, req); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "listItemsExport validate.StructCtx").
			Msg("impossible to get list items export: validator error")
		c.JSON(http.StatusBadRequest, gin.H{"error": "impossible to get list items export: validator error"})
		return
	}

	filter, err := req.ToModel()
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusBadRequest).
			Str("path", "listItemsExport c.ShouldBindQuery").
			Msg("impossible to get list items export")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("impossible to get list items export: %v", err.Error())})
		return
	}

	listItems, err := v1.service.ListItems(ctx, filter)
	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "listItemsExport v1.service.ListItems").
			Msg("failed to get list items export")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get list items export"})
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=items_export.csv")

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	if err := writeToCSV(writer, listItems.Items); err != nil {
		zlog.Logger.Error().
			Err(err).
			Int("status", http.StatusInternalServerError).
			Str("path", "listItemsExport writeToCSV").
			Msg("failed to get list items export")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get list items export"})
		return
	}

	zlog.Logger.Info().
		Int("status", http.StatusOK).
		Str("path", "listItemsExport").
		Msg("list items export successful")
}
