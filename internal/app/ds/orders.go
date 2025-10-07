package ds

import "time"


type Orders struct {
	ID                uint       `gorm:"primaryKey;column:id"`
	Status            int        `gorm:"column:status;not null"`
	CreationDate      time.Time  `gorm:"column:creation_date;not null"`
	CreatorID         uint       `gorm:"column:creator_id;not null"`
	Moderator         *bool      `gorm:"column:moderator"`
	Charge            *int       `gorm:"column:charge"`                  // Заряд аккумулятора (мАч)
	Email             *string    `gorm:"column:email;size:255"`         // Email
	Completion        *time.Time `gorm:"column:completion_date"`        // Дата завершения заявки
	Temperature       *float64   `gorm:"column:temperature"`            // Температура раствора (°C)
	ElectrolysisTime  *int       `gorm:"column:electrolysis_time"`      // Время электролиза (мин)
	Voltage           *float64   `gorm:"column:voltage"`                // Напряжение (В)
	AcidicSolution    *bool      `gorm:"column:acidic_solution"`        // Кислотный раствор
	Stirring          *bool      `gorm:"column:stirring"`               // Мешать раствор
	ElectrodeDistance *float64   `gorm:"column:electrode_distance"`     // Расстояние между электродами (мм)

	// связи
	Creator    Users           `gorm:"foreignKey:CreatorID"`
	ElectrLink []OrderToElectr `gorm:"foreignKey:OrderID"`
}

func (Orders) TableName() string {
    return "orders"
}