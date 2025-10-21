package handler

import (
	"RIP/internal/app/ds"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetAllElectrolysis(ctx *gin.Context) {
	query := ctx.Query("query")
	var list []ds.Electrolysis
	var err error

	if query == "" {
		list, err = h.Repository.GetAllElectrolysis()
	} else {
		list, err = h.Repository.SearchElectrolysisByTitle(query)
	}

	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	// Приводим к представлению, которое ожидает шаблон: ключ Image
	viewList := make([]gin.H, 0, len(list))
	for _, e := range list {
		img := ""
		if e.ImageURL != nil && *e.ImageURL != "" {
			img = *e.ImageURL
		} else if e.Image != nil && *e.Image != "" {
			img = *e.Image
		}
		viewList = append(viewList, gin.H{
			"ID":                  e.ID,
			"Title":               e.Title,
			"Text":                e.Text,
			"Image":               img,
			"BaseTime":            e.BaseTime,
			"BaseVoltage":         e.BaseVoltage,
			"MaterialCoefficient": e.MaterialCoefficient,
		})
	}

	order, err := h.Repository.GetDraftOrder(hardcodedUserID)
	var count int
	if err == nil && order != nil {
		if fullOrder, err := h.Repository.GetOrderWithElectrolysis(order.ID); err == nil && fullOrder != nil {
			count = len(fullOrder.ElectrLink)
		}
	}

	ctx.HTML(http.StatusOK, "electrolysisMainPage.html", gin.H{
		"electrolysis": viewList,
		"query":        query,
		"count":        count,
		"order":        order,
	})
}

func (h *Handler) GetElectrolysisByID(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	e, err := h.Repository.GetElectrolysisByID(id)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}
	img := ""
	if e.ImageURL != nil && *e.ImageURL != "" {
		img = *e.ImageURL
	} else if e.Image != nil && *e.Image != "" {
		img = *e.Image
	}
	ctx.HTML(http.StatusOK, "electrolysis_card.html", gin.H{
		"electrolysis": gin.H{
			"ID":                  e.ID,
			"Title":               e.Title,
			"Text":                e.Text,
			"Image":               img,
			"BaseTime":            e.BaseTime,
			"BaseVoltage":         e.BaseVoltage,
			"MaterialCoefficient": e.MaterialCoefficient,
		},
	})
}
