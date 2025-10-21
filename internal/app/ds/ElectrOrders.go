package ds

import "time"


type ElectrOrders struct {
	ID                uint       `gorm:"primaryKey;column:id"`
	Status            int        `gorm:"column:status;not null"`
	CreationDate      time.Time  `gorm:"column:creation_date;not null"`
	CreatorID         uint       `gorm:"column:creator_id;not null"`
	ModeratorID       *uint      `gorm:"column:moderator_id"`           // Ссылка на ID модератора
	CompletionDate    *time.Time `gorm:"column:completion_date"`        // Дата завершения заявки
	Email             *string    `gorm:"column:email;size:255"`         // Email
	Charge            *int       `gorm:"column:charge"`                  // Заряд аккумулятора (мАч)
	Temperature       *float64   `gorm:"column:temperature"`            // Температура раствора (°C)
	ElectrolysisTime  *int       `gorm:"column:electrolysis_time"`      // Время электролиза (мин)
	Voltage           *float64   `gorm:"column:voltage"`                // Напряжение (В)
	AcidicSolution    *bool      `gorm:"column:acidic_solution"`        // Кислотный раствор
	Stirring          *bool      `gorm:"column:stirring"`               // Мешать раствор
	ElectrodeDistance *float64   `gorm:"column:electrode_distance"`     // Расстояние между электродами (мм)

	// связи
	Creator    Users           `gorm:"foreignKey:CreatorID"`
	Moderator  *Users          `gorm:"foreignKey:ModeratorID"` // Связь с модератором
	ElectrLink []OrderToElectr `gorm:"foreignKey:OrderID"`
}

func (ElectrOrders) TableName() string {
    return "orders"
}
