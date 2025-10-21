package ds

import "time"

type ElectrOrders struct {
	ID                uint       `gorm:"primaryKey;column:id" json:"id"`
	Status            int        `gorm:"column:status;not null" json:"status"`
	CreationDate      time.Time  `gorm:"column:creation_date;not null" json:"creation_date"`
	FormationDate     *time.Time `gorm:"column:formation_date" json:"formation_date"`
	CompletionDate    *time.Time `gorm:"column:completion_date" json:"completion_date"`
	CreatorID         uint       `gorm:"column:creator_id;not null" json:"creator_id"`
	ModeratorID       *uint      `gorm:"column:moderator_id" json:"moderator_id"`

	Email             *string  `gorm:"column:email;size:255" json:"email"`
	Charge            *int     `gorm:"column:charge" json:"charge"`
	Temperature       *float64 `gorm:"column:temperature" json:"temperature"`
	ElectrolysisTime  *int     `gorm:"column:electrolysis_time" json:"electrolysis_time"`
	Voltage           *float64 `gorm:"column:voltage" json:"voltage"`
	AcidicSolution    *bool    `gorm:"column:acidic_solution" json:"acidic_solution"`
	Stirring          *bool    `gorm:"column:stirring" json:"stirring"`
	ElectrodeDistance *float64 `gorm:"column:electrode_distance" json:"electrode_distance"`

	CalculatedValue *float64 `gorm:"column:calculated_value" json:"calculated_value"`

	Creator    Users           `gorm:"foreignKey:CreatorID" json:"creator"`
	Moderator  *Users          `gorm:"foreignKey:ModeratorID" json:"moderator"`
	ElectrLink []OrderToElectr `gorm:"foreignKey:OrderID" json:"electr_link"`
}

func (ElectrOrders) TableName() string {
	return "orders"
}
