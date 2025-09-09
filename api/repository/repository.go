package repository

import (
	"fmt"
	"strings"
)

type Repository struct {
}

func NewRepository() (*Repository, error) {
	return &Repository{}, nil
}

// electrCards

type ElectrCards struct {
	ID    int
	Title string
	Text  string
	Image string
}

func (r *Repository) GetElectrCards() ([]ElectrCards, error) {
	electrCards := []ElectrCards{
		{
			ID:    1,
			Title: "Хлорид натрия (NaCl)",
			Text:  "Электролиз водного раствора NaCl: на катоде выделяется водород (H₂), на аноде — хлор (Cl₂), в растворе образуется NaOH.",
			Image: "http://localhost:9000/images/card1.png",
		},
		{
			ID:    2,
			Title: "Хлорид меди (II) (CuCl₂)",
			Text:  "Электролиз раствора CuCl₂: на катоде осаждается медь (Cu), на аноде выделяется хлор (Cl₂).",
			Image: "http://localhost:9000/images/card2.png",
		},
		{
			ID:    3,
			Title: "Сульфат натрия (Na₂SO₄)",
			Text:  "Электролиз раствора Na₂SO₄: на катоде выделяется водород (H₂), на аноде — кислород (O₂). Соль остаётся в растворе.",
			Image: "http://localhost:9000/images/card3.png",
		},
		{
			ID:    4,
			Title: "Индивидуальный процесс",
			Text:  "Выберите другой раствор соли и рассчитайте продукты электролиза на катоде и аноде. Универсальная услуга для нестандартных случаев.",
			Image: "http://localhost:9000/images/card4.jpg",
		},
	}

	if len(electrCards) == 0 {
		return nil, fmt.Errorf("массив пустой")
	}

	return electrCards, nil
}

func (r *Repository) GetElectrCard(id int) (ElectrCards, error) {
	electrCards, err := r.GetElectrCards()
	if err != nil {
		return ElectrCards{}, err
	}

	for _, electrCard := range electrCards {
		if electrCard.ID == id {
			return electrCard, nil
		}
	}

	return ElectrCards{}, fmt.Errorf("услуга по электролизу не найдена")
}

func (r *Repository) GetElectrCardsByTitle(title string) ([]ElectrCards, error) {
	electrCards, err := r.GetElectrCards()
	if err != nil {
		return []ElectrCards{}, err
	}

	var result []ElectrCards
	for _, electrCard := range electrCards {
		if strings.Contains(strings.ToLower(electrCard.Title), strings.ToLower(title)) {
			result = append(result, electrCard)
		}
	}

	return result, nil
}

// orders

type Orders struct {
	ID_order int
	ElectrCards  []ElectrCards
}

func (r *Repository) GetOrders() ([]Orders, error) {
	electrCards, err := r.GetElectrCards()
	if err != nil {
		return nil, err
	}

	orders := []Orders{
		{
			ID_order: 1,
			ElectrCards: electrCards,
			//ElectrCards: []ElectrCards{
			//	electrCards[0],
			//	electrCards[1],
			//	electrCards[2],
			//},
		},
	}

	return orders, nil
}

func (r *Repository) GetOrder(id int) (Orders, error) {
	orders, err := r.GetOrders()
	if err != nil {
		return Orders{}, err
	}

	for _, order := range orders {
		if order.ID_order == id {
			return order, nil
		}
	}

	return Orders{}, fmt.Errorf("заказ не найден")
}
