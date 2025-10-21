package ds

type OrderToElectr struct {
	ID             uint    `gorm:"primaryKey;column:id" json:"id"`
	OrderID        uint    `gorm:"column:order_id;not null;uniqueIndex:idx_order_electrolysis" json:"order_id"`
	ElectrolysisID uint    `gorm:"column:electrolysis_id;not null;uniqueIndex:idx_order_electrolysis" json:"electrolysis_id"`
	Description    *string `gorm:"column:description;type:text" json:"description"`

	Quantity  *int  `gorm:"column:quantity" json:"quantity"`
	SortOrder *int  `gorm:"column:sort_order" json:"sort_order"`
	IsPrimary *bool `gorm:"column:is_primary" json:"is_primary"`

	Order        ElectrOrders `gorm:"foreignKey:OrderID" json:"order"`
	Electrolysis Electrolysis `gorm:"foreignKey:ElectrolysisID" json:"electrolysis"`
}

func (OrderToElectr) TableName() string {
	return "order_to_electr"
}
