package handler

import (
	"RIP/internal/app/ds"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"io"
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

// DELETE /api/electrolysis/:id
func (h *Handler) DeleteElectrolysis(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	// 1. Сначала получаем данные об услуге, чтобы знать URL картинки
	electrolysis, err := h.Repository.GetElectrolysisByID(uint(id))
	if err != nil {
		h.errorHandler(c, http.StatusNotFound, err)
		return
	}

	// 2. Если картинки нет, просто удаляем запись и возвращаем JSON
	if electrolysis.ImageURL == nil || *electrolysis.ImageURL == "" {
		if err := h.Repository.DeleteElectrolysis(uint(id)); err != nil {
			h.errorHandler(c, http.StatusInternalServerError, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "deleted (no image)"})
		return
	}

	// 3. Если картинка есть — скачиваем её, чтобы показать напоследок
	// Нам нужно вытащить чистое имя файла из URL для MinIO
	// URL: http://minio:9000/images/Images/123.jpg -> ObjectName: Images/123.jpg
	// В твоем коде (repository.go) имя объекта формируется как "Images/" + filename
	// Самый простой способ получить объект — запросить его через HTTP GET (раз уж у нас есть публичная ссылка)
	// Или добавить метод GetImageStream в репозиторий.
	
	// Пойдем простым путем: сделаем GET запрос к MinIO (или файловому серверу) сами к себе
	resp, err := http.Get(*electrolysis.ImageURL)
	var imageBytes []byte
	var contentType string

	if err == nil && resp.StatusCode == http.StatusOK {
		imageBytes, _ = io.ReadAll(resp.Body)
		contentType = resp.Header.Get("Content-Type")
		resp.Body.Close()
	}

	// 4. Удаляем запись и файл (штатная логика репозитория)
	if err := h.Repository.DeleteElectrolysis(uint(id)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	// 5. Возвращаем картинку, которую только что удалили
	if len(imageBytes) > 0 {
		c.Data(http.StatusOK, contentType, imageBytes)
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "deleted (image could not be retrieved)"})
	}
}




// POST /api/electrolysis/:id/image
func (h *Handler) UploadElectrolysisImage(c *gin.Context) {
	// 1. Получаем ID
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	// 2. Получаем файл из формы
	file, err := c.FormFile("file")
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	// 3. Вызываем репозиторий (сохранение в MinIO и обновление БД)
	// Нам не важен url возврата, так как мы отдадим сам файл
	_, err = h.Repository.UploadElectrolysisImage(uint(id), file)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	// 4. Открываем загруженный файл (он лежит во временной папке сервера)
	srcFile, err := file.Open()
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}
	defer srcFile.Close()

	// 5. Отправляем содержимое файла обратно клиенту
	// Insomnia увидит Content-Type (image/jpeg или png) и сразу покажет картинку
	c.DataFromReader(http.StatusOK, file.Size, file.Header.Get("Content-Type"), srcFile, nil)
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
