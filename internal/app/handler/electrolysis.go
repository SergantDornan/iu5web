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

	order, err := h.Repository.GetDraftOrder(hardcodedUserID)
	var count int
	if err == nil && order != nil {
		// Загружаем полный заказ со связями для точного подсчета
		fullOrder, err := h.Repository.GetOrderWithElectrolysis(order.ID)
		if err == nil && fullOrder != nil {
			count = len(fullOrder.ElectrLink)
		}
	}

	ctx.HTML(http.StatusOK, "electrolysisMainPage.html", gin.H{
		"electrolysis": list,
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
	ctx.HTML(http.StatusOK, "electrolysis_card.html", gin.H{"electrolysis": e})
}
