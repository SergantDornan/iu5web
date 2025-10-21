package handler

import (
    "net/http"

    "RIP/internal/app/ds"

    "github.com/gin-gonic/gin"
)

func (h *Handler) RegisterUserAPI(c *gin.Context) {
    var in ds.Users
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    if err := h.Repository.RegisterUser(&in); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, in)
}

func (h *Handler) GetMeAPI(c *gin.Context) {
    // В ЛР‑3 пользователь-«создатель» фиксируется константой
    u, err := h.Repository.GetUserByID(currentCreatorID())
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, u)
}

func (h *Handler) UpdateMeAPI(c *gin.Context) {
    var patch map[string]interface{}
    if err := c.ShouldBindJSON(&patch); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    if err := h.Repository.UpdateUser(currentCreatorID(), patch); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) LoginAPI(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func (h *Handler) LogoutAPI(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
