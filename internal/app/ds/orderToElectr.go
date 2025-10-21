package ds

type OrderToElectr struct {
	ID             uint    `gorm:"primaryKey;column:id"`
	OrderID        uint    `gorm:"column:order_id;not null;uniqueIndex:idx_order_electrolysis"`
	ElectrolysisID uint    `gorm:"column:electrolysis_id;not null;uniqueIndex:idx_order_electrolysis"`
	Description    *string `gorm:"column:description;type:text"`

	// связи
	Order        ElectrOrders `gorm:"foreignKey:OrderID"`
	Electrolysis Electrolysis `gorm:"foreignKey:ElectrolysisID"`
}

func (OrderToElectr) TableName() string {
    return "order_to_electr"
}
