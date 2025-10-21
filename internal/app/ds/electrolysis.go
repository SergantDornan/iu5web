package ds

type Electrolysis struct {
	ID       uint     `gorm:"primaryKey;column:id"`
	Title    string   `gorm:"column:title;size:255;not null"`
	Text     string   `gorm:"column:text;not null"`
	Image    *string  `gorm:"column:image;size:255"`
	Status   *bool    `gorm:"column:status"`
	
	// Поля для расчета
	BaseTime            *int     `gorm:"column:base_time"`             // Базовое время (мин)
	BaseVoltage         *float64 `gorm:"column:base_voltage"`          // Базовое напряжение (В)
	MaterialCoefficient *float64 `gorm:"column:material_coefficient"`  // Коэффициент материала

	// связи
	OrderLinks []OrderToElectr `gorm:"foreignKey:ElectrolysisID"`
}

func (Electrolysis) TableName() string {
    return "electrolysis"
}
