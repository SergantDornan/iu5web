package ds

// Order — заказ/заявка (соответствует order.html)
type Order struct {
    ID          uint       `gorm:"primaryKey;column:id"`
    ElectrCardID uint      `gorm:"column:electr_card_id"`
    ElectrCard  ElectrCard `gorm:"foreignKey:ElectrCardID"`
    ClientName  *string    `gorm:"column:client_name"`
    ClientPhone *string    `gorm:"column:client_phone"`
    Status      int        `gorm:"column:status;default:1"`
}