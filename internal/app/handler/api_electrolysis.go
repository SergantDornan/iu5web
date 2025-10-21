package handler

import (
    "io"
    "net/http"
    "strconv"

    "RIP/internal/app/ds"

    "github.com/gin-gonic/gin"
    "log"
)

func (h *Handler) GetElectrolysisListAPI(c *gin.Context) {
    query := c.Query("title")
    var list []ds.Electrolysis
    var err error
    if query == "" {
        list, err = h.Repository.GetAllElectrolysis()
    } else {
        list, err = h.Repository.SearchElectrolysisByTitle(query)
    }
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }

    // Иконка корзины в составе списка: id черновика и count
    draftID := uint(0)
    count := int64(0)
    if ord, err := h.Repository.GetDraftOrder(currentCreatorID()); err == nil && ord != nil {
        draftID = ord.ID
        count, _ = h.Repository.CountDraftItems(ord.ID)
    }

    c.JSON(http.StatusOK, gin.H{
        "items":            list,
        "draft_order_id":   draftID,
        "draft_items_count": count,
    })
}

func (h *Handler) GetElectrolysisByIDAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    e, err := h.Repository.GetElectrolysisByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, e)
}

func (h *Handler) CreateElectrolysisAPI(c *gin.Context) {
    var in ds.Electrolysis
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    in.Status = ds.StatusDraft 
    if err := h.Repository.CreateElectrolysis(&in); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, in)
}

func (h *Handler) UpdateElectrolysisAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var in ds.Electrolysis
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    in.ID = uint(id)
    if err := h.Repository.UpdateElectrolysis(&in); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, in)
}

func (h *Handler) DeleteElectrolysisAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))

    // 1. Получаем запись и ОБЯЗАТЕЛЬНО обрабатываем ошибку
    rec, err := h.Repository.GetElectrolysisByID(id)
    if err != nil {
        // Если запись не найдена или другая ошибка БД, возвращаем ошибку клиенту
        c.JSON(http.StatusNotFound, gin.H{"status": "error", "description": "record not found"})
        return
    }

    // 2. Если запись найдена, проверяем наличие изображения и удаляем его
    if rec.ImageURL != nil {
        if err := h.Repository.DeleteObjectIfExists(*rec.ImageURL); err != nil {
            // Логируем ошибку Minio, но продолжаем основной процесс удаления
            log.Printf("Failed to delete object from Minio: %v", err)
        }
    }

    // 3. Удаляем запись из базы данных
    if err := h.Repository.DeleteElectrolysisDB(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}


func (h *Handler) UploadElectrolysisImageAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    rec, err := h.Repository.GetElectrolysisByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"status": "error", "description": err.Error()})
        return
    }
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": "file required"})
        return
    }
    src, err := file.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    defer src.Close()

    data, err := io.ReadAll(src)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }

    // Удалить старое изображение (если было) и загрузить новое
   // Правильный код
if rec.ImageURL != nil {
    if err := h.Repository.DeleteObjectIfExists(*rec.ImageURL); err != nil {
        log.Printf("Failed to delete old object from Minio: %v", err)
    }
}

    url, err := h.Repository.SaveElectrolysisImage(rec, file.Filename, data)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    rec.ImageURL = &url
    _ = h.Repository.UpdateElectrolysis(rec)

    c.JSON(http.StatusOK, gin.H{"image_url": url})
}

func (h *Handler) AddElectrolysisToDraftAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    ord, err := h.Repository.EnsureDraftOrder(currentCreatorID())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    if err := h.Repository.AddElectrolysisToOrder(ord.ID, uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    cnt, _ := h.Repository.CountDraftItems(ord.ID)
    c.JSON(http.StatusOK, gin.H{"order_id": ord.ID, "count": cnt})
}
