package ds

// Users соответствует таблице "users"
// Пользователи системы (для Django используется системная таблица)
type Users struct {
    ID        uint   `gorm:"primaryKey;column:id"`
    FullName  string `gorm:"column:full_name;size:255;not null"`
    Username  string `gorm:"column:username;size:255;not null;unique"`
    Password  string `gorm:"column:password;size:255;not null"`
    Moderator bool   `gorm:"column:moderator;not null;default:false"`

    // --- СВЯЗИ ---
    // Отношение "один-ко-многим": один пользователь может иметь много заявок
    CreatedOrders   []ElectrOrder `gorm:"foreignKey:CreatorID"`
    ModeratedOrders []ElectrOrder `gorm:"foreignKey:ModeratorID"`
}

func (Users) TableName() string {
    return "users"
}