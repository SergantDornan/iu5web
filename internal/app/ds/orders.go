package ds

import "time"

type Orders struct {
	ID           uint       `gorm:"primaryKey;column:id"`
	Status       int        `gorm:"column:status;not null"`
	CreationDate time.Time  `gorm:"column:creation_date;not null"`
	CreatorID    uint       `gorm:"column:creator_id;not null"`
	Moderator    *bool      `gorm:"column:moderator"`
	Charge       *int       `gorm:"column:charge"`
	Email        *string    `gorm:"column:email;size:255"`
	Completion   *time.Time `gorm:"column:completion_date"`

	// связи
	Creator    Users          `gorm:"foreignKey:CreatorID"`
	ElectrLink []OrderToElectr `gorm:"foreignKey:OrderID"`
}

func (Orders) TableName() string {
    return "orders"
}