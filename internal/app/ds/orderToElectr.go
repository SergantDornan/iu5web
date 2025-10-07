package ds

type OrderToElectr struct {
	ID              uint         `gorm:"primaryKey;column:id"`
	OrderID         uint         `gorm:"column:order_id;not null"`
	ElectrolysisID  uint         `gorm:"column:electrolysis_id;not null"`
	Description     *string      `gorm:"column:description;type:text"`

	// связи
	Order       Orders       `gorm:"foreignKey:OrderID"`
	Electrolysis Electrolysis `gorm:"foreignKey:ElectrolysisID"`
}

func (OrderToElectr) TableName() string {
    return "order_to_electr"
}