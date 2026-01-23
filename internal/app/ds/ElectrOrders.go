package ds

import "time"

// ElectrOrder соответствует таблице "orders"
// Это заявки по электролизу от пользователей
type ElectrOrder struct {
	ID                uint       `gorm:"primaryKey;column:id"`
	Status            int        `gorm:"column:status;not null;default:1"`
	CreationDate      time.Time  `gorm:"column:creation_date;not null"`
	FormationDate     *time.Time `gorm:"column:formation_date"`
	CompletionDate    *time.Time `gorm:"column:completion_date"`
	CreatorID         uint       `gorm:"column:creator_id;not null"`
	ModeratorID       *uint      `gorm:"column:moderator_id"`
	Email             *string    `gorm:"column:email;size:255"`
	Charge            *int       `gorm:"column:charge"`
	Temperature       *float64   `gorm:"column:temperature"`
	ElectrolysisTime  *int       `gorm:"column:electrolysis_time"`
	Voltage           *float64   `gorm:"column:voltage"`
	AcidicSolution    *bool      `gorm:"column:acidic_solution"`
	Stirring          *bool      `gorm:"column:stirring"`
	ElectrodeDistance *float64   `gorm:"column:electrode_distance"`
	CalculatedValue   *float64   `gorm:"column:calculated_value"`
	//CalculatedCount   int       `json:"calculated_count"` 
	// --- СВЯЗИ ---
	Creator    Users           `gorm:"foreignKey:CreatorID"`
	Moderator  *Users          `gorm:"foreignKey:ModeratorID"`
	ElectrLink []OrderToElectr `gorm:"foreignKey:OrderID"`
}

func (ElectrOrder) TableName() string {
	return "orders"
}