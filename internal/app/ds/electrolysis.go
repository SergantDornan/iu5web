package ds

type Electrolysis struct {
	ID       uint     `gorm:"primaryKey;column:id"`
	Title    string   `gorm:"column:title;size:255;not null"`
	Text     string   `gorm:"column:text;not null"`
	Image    *string  `gorm:"column:image;size:255"`
	Status   *bool    `gorm:"column:status"` // true = активна, false = удалена
	Duration *int     `gorm:"column:duration"` // пример предметного поля (длительность процедуры)

	// связи
	OrderLinks []OrderToElectr `gorm:"foreignKey:ElectrolysisID"`
}

func (Electrolysis) TableName() string {
    return "electrolysis"
}