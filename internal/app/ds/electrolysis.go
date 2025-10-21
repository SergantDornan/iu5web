package ds

type Electrolysis struct {
	ID                  uint     `gorm:"primaryKey;column:id" json:"id"`
	Title               string   `gorm:"column:title;size:255;not null" json:"title"`
	Text                string   `gorm:"column:text;type:text" json:"text"`
	Status              int      `gorm:"column:status;not null;default:1" json:"status"`
	// Основной URL, который пишется при загрузке в MinIO
	ImageURL            *string  `gorm:"column:image_url" json:"image_url"`
	// Совместимость со старыми данными/скриптами заполнения
	Image               *string  `gorm:"column:image" json:"image"`
	BaseTime            *int     `gorm:"column:base_time" json:"base_time"`                       // минуты
	BaseVoltage         *float64 `gorm:"column:base_voltage" json:"base_voltage"`                 // В
	MaterialCoefficient *float64 `gorm:"column:material_coefficient" json:"material_coefficient"` // формула
}

func (Electrolysis) TableName() string {
	return "electrolysis"
}
