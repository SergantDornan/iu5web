package repository

import (
	"RIP/internal/app/ds"
	"errors"
)

func (r *Repository) GetDraftOrder(userID uint) (*ds.Orders, error) {
	var order ds.Orders
	err := r.db.Where("creator_id = ? AND status = ?", userID, ds.StatusDraft).First(&order).Error
	return &order, err
}

func (r *Repository) CreateOrder(order *ds.Orders) error {
	return r.db.Create(order).Error
}

func (r *Repository) AddElectrolysisToOrder(orderID, electrolysisID uint) error {
	var count int64
	r.db.Model(&ds.OrderToElectr{}).
		Where("order_id = ? AND electrolysis_id = ?", orderID, electrolysisID).
		Count(&count)
	if count > 0 {
		return errors.New("already added")
	}

	link := ds.OrderToElectr{
		OrderID:        orderID,
		ElectrolysisID: electrolysisID,
	}
	return r.db.Create(&link).Error
}

func (r *Repository) GetOrderWithElectrolysis(orderID uint) (*ds.Orders, error) {
	var order ds.Orders
	err := r.db.Preload("ElectrLink.Electrolysis").First(&order, orderID).Error
	if err != nil {
		return nil, err
	}

	if order.Status == ds.StatusDeleted {
		return nil, errors.New("order deleted")
	}
	return &order, nil
}

func (r *Repository) LogicalDeleteOrder(orderID uint) error {
	// SQL UPDATE вместо ORM
	return r.db.Exec("UPDATE orders SET status = ? WHERE id = ?", ds.StatusDeleted, orderID).Error
}
