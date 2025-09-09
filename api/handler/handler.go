package handler

import (
	"electrolysis/api/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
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
	var electrCards []repository.ElectrCards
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

	count := 0
	for _, order := range orders {
		for _, electrCard := range order.ElectrCards {
			for _, f := range electrCards {
				if electrCard.ID == f.ID {
					count++
				}
			}
		}
	}

	ctx.HTML(http.StatusOK, "electrolysisMainPage.html", gin.H{
		"electrolysis": electrCards,
		"query":   searchQuery,
		"count":   count,
	})
}

func (h *Handler) GetElectrCard(ctx *gin.Context) {
	idStr := ctx.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		logrus.Error(err)
	}

	electrCard, err := h.Repository.GetElectrCard(id)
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

	order, err := h.Repository.GetOrder(id)
	if err != nil {
		logrus.Error(err)
	}

	// считаем количество факторов только в выбранном заказе
	count := len(order.ElectrCards)

	ctx.HTML(http.StatusOK, "order.html", gin.H{
		"order": order,
		"count": count,
	})
}

