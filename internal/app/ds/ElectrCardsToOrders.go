package ds

type ElectrCardsToOrders struct{
    OrderID          uint       `gorm:"primaryKey;order_id"`
    ElectrCardID uint      `gorm:"primaryKey;electr_card_id"`
    Parameters *string `gorm:"column:param;type:text;default:null"`
}