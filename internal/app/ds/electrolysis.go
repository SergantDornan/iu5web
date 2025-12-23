package ds

// Electrolysis соответствует таблице "electrolysis"
// Это справочник всех возможных электролизов/услуг
type Electrolysis struct {
	ID                  uint     `gorm:"primaryKey;column:id"`
	Title               string   `gorm:"column:title;size:255;not null"`
	Text                string   `gorm:"column:text;not null"`
	ImageURL            *string  `gorm:"column:image_url;size:255"`
	BaseTime            *int     `gorm:"column:base_time"`
	BaseVoltage         *float64 `gorm:"column:base_voltage"`
	MaterialCoefficient *float64 `gorm:"column:material_coefficient"`
	Status              *bool    `gorm:"column:status;not null;default:true"`

	// --- СВЯЗИ ---
	// Отношение "один-ко-многим" к связующей таблице заявок
	OrderLinks []OrderToElectr `gorm:"foreignKey:ElectrolysisID"`
	
	// НОВОЕ: Отношение "один-ко-многим" к медиа файлам
	MediaFiles []Media `gorm:"foreignKey:ElectrolysisID"`
}

func (Electrolysis) TableName() string {
	return "electrolysis"
}
