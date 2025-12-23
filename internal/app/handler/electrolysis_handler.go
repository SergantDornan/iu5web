package handler

import (
	"RIP/internal/app/ds"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// === МЕТОД, КОТОРОГО НЕ ХВАТАЛО ===
// POST /api/order/draft/electrolysis/:electrolysis_id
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
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Electrolysis added to draft"})
}

// === ОСТАЛЬНЫЕ МЕТОДЫ ЭЛЕКТРОЛИЗА ===

func (h *Handler) GetElectrolysis(c *gin.Context) {
	title := c.Query("title")
	minV := c.Query("min_voltage")
	maxV := c.Query("max_voltage")

	items, err := h.Repository.SearchElectrolysis(title, minV, maxV)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	var dtos []ds.ElectrolysisDTO
	for _, item := range items {
		dtos = append(dtos, ds.ElectrolysisDTO{
			ID:          item.ID,
			Title:       item.Title,
			Text:        item.Text,
			ImageURL:    item.ImageURL,
			BaseTime:    item.BaseTime,
			BaseVoltage: item.BaseVoltage,
		})
	}

	c.JSON(http.StatusOK, ds.PaginatedResponse{
		Items: dtos,
		Total: int64(len(dtos)),
	})
}

func (h *Handler) GetElectrolysisByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	item, err := h.Repository.GetElectrolysisByID(uint(id))
	if err != nil {
		h.errorHandler(c, http.StatusNotFound, err)
		return
	}

	var mediaDTOs []ds.MediaDTO
	for _, m := range item.MediaFiles {
		mediaDTOs = append(mediaDTOs, ds.MediaDTO{
			ID:   m.ID,
			URL:  m.URL,
			Type: m.Type,
		})
	}

	resp := ds.ElectrolysisDTO{
		ID:                  item.ID,
		Title:               item.Title,
		Text:                item.Text,
		ImageURL:            item.ImageURL,
		BaseTime:            item.BaseTime,
		BaseVoltage:         item.BaseVoltage,
		MaterialCoefficient: item.MaterialCoefficient,
		Status:              item.Status,
		MediaFiles:          mediaDTOs,
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) CreateElectrolysis(c *gin.Context) {
	var req ds.ElectrolysisCreateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	newItem := ds.Electrolysis{
		Title:               req.Title,
		Text:                req.Text,
		BaseTime:            req.BaseTime,
		BaseVoltage:         req.BaseVoltage,
		MaterialCoefficient: req.MaterialCoefficient,
	}

	if err := h.Repository.CreateElectrolysis(newItem); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "created"})
}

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

	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Text != nil {
		updates["text"] = *req.Text
	}
	if req.BaseTime != nil {
		updates["base_time"] = *req.BaseTime
	}
	if req.BaseVoltage != nil {
		updates["base_voltage"] = *req.BaseVoltage
	}
	if req.MaterialCoefficient != nil {
		updates["material_coefficient"] = *req.MaterialCoefficient
	}

	if err := h.Repository.UpdateElectrolysis(uint(id), updates); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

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
	c.JSON(http.StatusNoContent, gin.H{"message": "deleted"})
}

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

	url, err := h.Repository.UploadElectrolysisImage(uint(id), file)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

// UploadElectrolysisMedia (НОВЫЙ)
func (h *Handler) UploadElectrolysisMedia(c *gin.Context) {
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

	ext := strings.ToLower(filepath.Ext(file.Filename))
	mediaType := "image"
	if ext == ".mp4" || ext == ".mov" || ext == ".avi" || ext == ".mkv" || ext == ".webm" {
		mediaType = "video"
	}

	// Передаем файл в репозиторий
	url, err := h.Repository.AddMedia(uint(id), file, mediaType)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url, "type": mediaType})
}

func (h *Handler) DeleteMedia(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.DeleteMedia(uint(id)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusNoContent, gin.H{"message": "media deleted"})
}
