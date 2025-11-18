package handler

import (
	"RIP/internal/app/ds"
	//"RIP/internal/app/redis"
	//"RIP/internal/app/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GET /api/electrolysis - список электролизов с фильтрацией

// GetElectrolysis godoc
// @Summary      Получить список электролизов (все)
// @Description  Возвращает постраничный список электролизов.
// @Tags         electrolysis
// @Produce      json
// @Param        title query string false "Фильтр по названию электролиза"
// @Success      200 {object} ds.PaginatedResponse
// @Failure      500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router       /electrolysis [get]
func (h *Handler) GetElectrolysis(c *gin.Context) {
	title := c.Query("title")

	electrolysis, total, err := h.Repository.ElectrolysisList(title)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	var electrolysisDTOs []ds.ElectrolysisDTO
	for _, e := range electrolysis {
		electrolysisDTOs = append(electrolysisDTOs, ds.ElectrolysisDTO{
			ID:                  e.ID,
			Title:               e.Title,
			Text:                e.Text,
			ImageURL:            e.ImageURL,
			BaseTime:            e.BaseTime,
			BaseVoltage:         e.BaseVoltage,
			MaterialCoefficient: e.MaterialCoefficient,
			Status:              e.Status,
		})
	}

	c.JSON(http.StatusOK, ds.PaginatedResponse{
		Items: electrolysisDTOs,
		Total: total,
	})
}

// GET /api/electrolysis/:id - один электролиз

// GetElectrolysisById godoc
// @Summary      Получить один электролиз по ID (все)
// @Description  Возвращает детальную информацию об электролизе.
// @Tags         electrolysis
// @Produce      json
// @Param        id path int true "ID электролиза"
// @Success      200 {object} ds.ElectrolysisDTO
// @Failure      404 {object} map[string]string "Электролиз не найден"
// @Router       /electrolysis/{id} [get]
func (h *Handler) GetElectrolysisById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	electrolysis, err := h.Repository.GetElectrolysisByID(id)
	if err != nil {
		h.errorHandler(c, http.StatusNotFound, err)
		return
	}

	electrolysiDTO := ds.ElectrolysisDTO{
		ID:                  electrolysis.ID,
		Title:               electrolysis.Title,
		Text:                electrolysis.Text,
		ImageURL:            electrolysis.ImageURL,
		BaseTime:            electrolysis.BaseTime,
		BaseVoltage:         electrolysis.BaseVoltage,
		MaterialCoefficient: electrolysis.MaterialCoefficient,
		Status:              electrolysis.Status,
	}

	c.JSON(http.StatusOK, electrolysiDTO)
}

// POST /api/electrolysis - создание электролиза

// CreateElectrolysis godoc
// @Summary      Создать новый электролиз (только модератор)
// @Description  Создает новую запись об электролизе.
// @Tags         electrolysis
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        electrolysisData body ds.ElectrolysisCreateRequest true "Данные нового электролиза"
// @Success      201 {object} ds.ElectrolysisDTO
// @Failure      400 {object} map[string]string "Ошибка валидации"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      403 {object} map[string]string "Доступ запрещен (не модератор)"
// @Router       /electrolysis [post]
func (h *Handler) CreateElectrolysis(c *gin.Context) {
	var req ds.ElectrolysisCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	statusValue := true

	electrolysis := ds.Electrolysis{
		Title:               req.Title,
		Text:                req.Text,
		BaseTime:            req.BaseTime,
		BaseVoltage:         req.BaseVoltage,
		MaterialCoefficient: req.MaterialCoefficient,
		Status:              &statusValue,
	}

	if err := h.Repository.CreateElectrolysis(&electrolysis); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	electrolysiDTO := ds.ElectrolysisDTO{
		ID:                  electrolysis.ID,
		Title:               electrolysis.Title,
		Text:                electrolysis.Text,
		ImageURL:            electrolysis.ImageURL,
		BaseTime:            electrolysis.BaseTime,
		BaseVoltage:         electrolysis.BaseVoltage,
		MaterialCoefficient: electrolysis.MaterialCoefficient,
		Status:              electrolysis.Status,
	}

	c.JSON(http.StatusCreated, electrolysiDTO)
}

// PUT /api/electrolysis/:id - обновление электролиза

// UpdateElectrolysis godoc
// @Summary      Обновить электролиз (только модератор)
// @Description  Обновляет информацию о существующем электролизе.
// @Tags         electrolysis
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id path int true "ID электролиза"
// @Param        updateData body ds.ElectrolysisUpdateRequest true "Данные для обновления"
// @Success      200 {object} ds.ElectrolysisDTO
// @Failure      400 {object} map[string]string "Ошибка валидации"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      403 {object} map[string]string "Доступ запрещен"
// @Router       /electrolysis/{id} [put]
func (h *Handler) UpdateElectrolysis(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	var req ds.ElectrolysisUpdateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	electrolysis, err := h.Repository.UpdateElectrolysis(uint(id), req)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	electrolysiDTO := ds.ElectrolysisDTO{
		ID:                  electrolysis.ID,
		Title:               electrolysis.Title,
		Text:                electrolysis.Text,
		ImageURL:            electrolysis.ImageURL,
		BaseTime:            electrolysis.BaseTime,
		BaseVoltage:         electrolysis.BaseVoltage,
		MaterialCoefficient: electrolysis.MaterialCoefficient,
		Status:              electrolysis.Status,
	}

	c.JSON(http.StatusOK, electrolysiDTO)
}

// DELETE /api/electrolysis/:id - удаление электролиза

// DeleteElectrolysis godoc
// @Summary      Удалить электролиз (только модератор)
// @Description  Удаляет электролиз из системы.
// @Tags         electrolysis
// @Security     ApiKeyAuth
// @Param        id path int true "ID электролиза для удаления"
// @Success      204 "No Content"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      403 {object} map[string]string "Доступ запрещен"
// @Router       /electrolysis/{id} [delete]
func (h *Handler) DeleteElectrolysis(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.DeleteElectrolysis(uint(id)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Электролиз удален",
	})
}

// POST r/api/orde/draft/electrolysis/:electrolysis_id - добавление электролиза в черновик

// AddElectrolysisToDraft godoc
// @Summary      Добавить электролиз в черновик заявки (все)
// @Description  Находит или создает черновик заявки для текущего пользователя и добавляет в него электролиз.
// @Tags         electrolysis
// @Security     ApiKeyAuth
// @Param        electrolysis_id path int true "ID электролиза для добавления"
// @Success      201 {object} map[string]string "Сообщение об успехе"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router       /order/draft/electrolysis/{electrolysis_id} [post]
func (h *Handler) AddElectrolysisToDraft(c *gin.Context) {
	electrolysisID, err := strconv.Atoi(c.Param("electrolysis_id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}

	if err := h.Repository.AddElectrolysisToDraft(userID, uint(electrolysisID)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Черновик создан. Электролиз добавлен в черновик.",
	})
}

// POST /api/electrolysis/:id/image - загрузка изображения электролиза

// UploadElectrolysisImage godoc
// @Summary      Загрузить изображение для электролиза (только модератор)
// @Description  Загружает и привязывает изображение к электролизу.
// @Tags         electrolysis
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id path int true "ID электролиза"
// @Param        file formData file true "Файл изображения"
// @Success      200 {object} map[string]string "URL загруженного изображения"
// @Failure      400 {object} map[string]string "Файл не предоставлен"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      403 {object} map[string]string "Доступ запрещен"
// @Router       /electrolysis/{id}/image [post]
func (h *Handler) UploadElectrolysisImage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	imageURL, err := h.Repository.UploadElectrolysisImage(uint(id), file)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"image": imageURL})
}