package ds

// ElectrCard — карточка услуги (соответствует electrolysis_card.html)
type ElectrCard struct {
    ID        uint    `gorm:"primaryKey;column:id"`
    Title     string  `gorm:"column:title;size:255;not null"`
    Price     *float64 `gorm:"column:price"`
    ShortDesc *string `gorm:"column:short_desc;type:text"`
}
