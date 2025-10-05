package handler

import (
	"electrolysis/api/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"electrolysis/api/ds"
)

type Handler struct {
	Repository *repository.Repository
}

func NewHandler(r *repository.Repository) *Handler {
	return &Handler{
		Repository: r,
	}
}

// electrCards

func (h *Handler) GetElectrCards(ctx *gin.Context) {
	var electrCards []ds.ElectrCard
	var err error

	searchQuery := ctx.Query("query")
	if searchQuery == "" {
		electrCards, err = h.Repository.GetElectrCards()
		if err != nil {
			logrus.Error(err)
		}
	} else {
		electrCards, err = h.Repository.GetElectrCardsByTitle(searchQuery)
		if err != nil {
			logrus.Error(err)
		}
	}

	orders, err := h.Repository.GetOrders()
	if err != nil {
		logrus.Error(err)
	}

	// теперь считаем только общее количество карточек в заказах
	count := len(orders)

	ctx.HTML(http.StatusOK, "electrolysisMainPage.html", gin.H{
		"electrolysis": electrCards,
		"query":        searchQuery,
		"count":        count,
	})
}

func (h *Handler) GetElectrCard(ctx *gin.Context) {
	idStr := ctx.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		logrus.Error(err)
	}

	electrCard, err := h.Repository.GetElectrCard(uint(id))
	if err != nil {
		logrus.Error(err)
	}

	ctx.HTML(http.StatusOK, "electrolysis_card.html", gin.H{
		"electrolysis": electrCard,
	})
}

// orders

func (h *Handler) GetOrders(ctx *gin.Context) {
	order, err := h.Repository.GetOrders()
	if err != nil {
		logrus.Error(err)
	}

	ctx.HTML(http.StatusOK, "electrolysis.html", gin.H{
		"order": order,
	})
}

func (h *Handler) GetOrder(ctx *gin.Context) {
	idStr := ctx.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		logrus.Error(err)
	}

	order, err := h.Repository.GetOrder(uint(id))
	if err != nil {
		logrus.Error(err)
	}

	ctx.HTML(http.StatusOK, "order.html", gin.H{
		"order": order,
	})
}
