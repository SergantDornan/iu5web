package ds

// OrderToElectr соответствует таблице "order_to_electr"
// Связующая таблица "многие-ко-многим" между заявками и электролизами
type OrderToElectr struct {
	ID             uint    `gorm:"primaryKey;column:id"`
	OrderID        uint    `gorm:"column:order_id;not null;uniqueIndex:idx_order_electrolysis"`
	ElectrolysisID uint    `gorm:"column:electrolysis_id;not null;uniqueIndex:idx_order_electrolysis"`
	Description    *string `gorm:"column:description;type:text"`
	Quantity       *int    `gorm:"column:quantity"`
	SortOrder      *int    `gorm:"column:sort_order"`
	IsPrimary      *bool   `gorm:"column:is_primary"`

	// --- СВЯЗИ ---
	Order        ElectrOrder  `gorm:"foreignKey:OrderID"`
	Electrolysis Electrolysis `gorm:"foreignKey:ElectrolysisID"`
}

func (OrderToElectr) TableName() string {
	return "order_to_electr"
}