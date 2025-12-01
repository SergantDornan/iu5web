package handler

import (
	"RIP/internal/app/ds"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GET /api/electrolysis - список электролизов с фильтрацией
// @Summary      Получить список электролизов (все)
// @Description  Возвращает постраничный список электролизов.
// @Tags         electrolysis
// @Produce      json
// @Param        title query string false "Фильтр по названию электролиза"
// @Param        min_voltage query number false "Минимальное напряжение"
// @Param        max_voltage query number false "Максимальное напряжение"
// @Success      200 {object} ds.PaginatedResponse
// @Failure      500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router       /electrolysis [get]
func (h *Handler) GetElectrolysis(c *gin.Context) {
	title := c.Query("title")

    // --- Чтение параметров фильтрации ---
    var minVolt *float64
    if val := c.Query("min_voltage"); val != "" {
        if v, err := strconv.ParseFloat(val, 64); err == nil {
            minVolt = &v
        }
    }

    var maxVolt *float64
    if val := c.Query("max_voltage"); val != "" {
        if v, err := strconv.ParseFloat(val, 64); err == nil {
            maxVolt = &v
        }
    }
    // ------------------------------------

    // Передаем параметры в репозиторий (ОБНОВЛЕННАЯ ФУНКЦИЯ)
	electrolysis, total, err := h.Repository.ElectrolysisList(title, minVolt, maxVolt)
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

// ... Остальные методы (Create, Update, Delete и т.д.) остаются без изменений, но я должен вернуть полный файл чтобы ты мог просто заменить ...

func (h *Handler) GetElectrolysisByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	electrolysis, err := h.Repository.GetElectrolysisByID(id)
	if err != nil {
		h.errorHandler(c, http.StatusNotFound, err)
		return
	}

	c.JSON(http.StatusOK, ds.ElectrolysisDTO{
		ID:                  electrolysis.ID,
		Title:               electrolysis.Title,
		Text:                electrolysis.Text,
		ImageURL:            electrolysis.ImageURL,
		BaseTime:            electrolysis.BaseTime,
		BaseVoltage:         electrolysis.BaseVoltage,
		MaterialCoefficient: electrolysis.MaterialCoefficient,
		Status:              electrolysis.Status,
	})
}

func (h *Handler) CreateElectrolysis(c *gin.Context) {
	var req ds.ElectrolysisCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	electrolysis := ds.Electrolysis{
		Title:               req.Title,
		Text:                req.Text,
		BaseTime:            req.BaseTime,
		BaseVoltage:         req.BaseVoltage,
		MaterialCoefficient: req.MaterialCoefficient,
	}

	if err := h.Repository.CreateElectrolysis(&electrolysis); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": electrolysis.ID})
}

func (h *Handler) UpdateElectrolysis(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	var req ds.ElectrolysisUpdateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	updatedElectrolysis, err := h.Repository.UpdateElectrolysis(uint(id), req)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, ds.ElectrolysisDTO{
		ID:                  updatedElectrolysis.ID,
		Title:               updatedElectrolysis.Title,
		Text:                updatedElectrolysis.Text,
		ImageURL:            updatedElectrolysis.ImageURL,
		BaseTime:            updatedElectrolysis.BaseTime,
		BaseVoltage:         updatedElectrolysis.BaseVoltage,
		MaterialCoefficient: updatedElectrolysis.MaterialCoefficient,
		Status:              updatedElectrolysis.Status,
	})
}

func (h *Handler) DeleteElectrolysis(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.DeleteElectrolysis(uint(id)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.Status(http.StatusOK)
}

func (h *Handler) AddElectrolysisToDraft(c *gin.Context) {
	electrolysisIDStr := c.Param("electrolysis_id")
	electrolysisID, err := strconv.Atoi(electrolysisIDStr)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	userIDVal, exists := c.Get("userID")
	if !exists {
		h.errorHandler(c, http.StatusUnauthorized, nil)
		return
	}
	userID := userIDVal.(uint)

	if err := h.Repository.AddElectrolysisToDraft(userID, uint(electrolysisID)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.Status(http.StatusOK)
}

func (h *Handler) UploadElectrolysisImage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	fileHeader, err := c.FormFile("image")
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	imageURL, err := h.Repository.UploadElectrolysisImage(uint(id), fileHeader)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"image_url": imageURL})
}
