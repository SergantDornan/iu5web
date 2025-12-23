package ds

type Media struct {
	ID             uint   `gorm:"primaryKey;column:id"`
	ElectrolysisID uint   `gorm:"column:electrolysis_id;not null"`
	URL            string `gorm:"column:url;not null"` 
	Type           string `gorm:"column:type;not null"` 
}

func (Media) TableName() string {
	return "media"
}
