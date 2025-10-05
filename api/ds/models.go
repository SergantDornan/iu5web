package ds

// статусы для заказов (пример)
const (
    StatusDraft   = 1
    StatusDeleted = 2
    StatusFormed  = 3
    StatusDone    = 4
)

// ElectrCard — карточка услуги (соответствует electrolysis_card.html)
type ElectrCard struct {
    ID        uint    `gorm:"primaryKey;column:id"`
    Title     string  `gorm:"column:title;size:255;not null"`
    Price     *float64 `gorm:"column:price"`
    ShortDesc *string `gorm:"column:short_desc;type:text"`
}

// Order — заказ/заявка (соответствует order.html)
type Order struct {
    ID          uint       `gorm:"primaryKey;column:id"`
    ElectrCardID uint      `gorm:"column:electr_card_id"`
    ElectrCard  ElectrCard `gorm:"foreignKey:ElectrCardID"`
    ClientName  *string    `gorm:"column:client_name"`
    ClientPhone *string    `gorm:"column:client_phone"`
    Status      int        `gorm:"column:status;default:1"`
}

type ElectrCardsToOrders struct{
    OrderID          uint       `gorm:"primaryKey;order_id"`
    ElectrCardID uint      `gorm:"primaryKey;electr_card_id"`
    Parameters *string `gorm:"column:param;type:text;default:null"`
}

type Users struct {
    ID        uint   `gorm:"primaryKey;column:id"`
    Username  string `gorm:"unique;column:username;size:255;not null"`
    Password  string `gorm:"unique;column:password;size:255;not null"`
    Moderator bool   `gorm:"column:moderator;not null"`

    // --- СВЯЗИ ---
    // Отношение "один-ко-многим": один пользователь может иметь много поисковых сессий.
    FraxSearchings []FraxSearching `gorm:"foreignKey:CreatorID"`
}

// compatibility alias
type ElectrolysisCard = ElectrCard