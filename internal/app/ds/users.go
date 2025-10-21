package ds

type Users struct {
    ID        uint   `gorm:"primaryKey;column:id" json:"id"`
    Username  string `gorm:"unique;column:username;size:255;not null" json:"username"`
    Password  string `gorm:"column:password;size:255;not null" json:"password"`
    Moderator bool   `gorm:"column:moderator;not null" json:"moderator"`

    CreatedOrders   []ElectrOrders `gorm:"foreignKey:CreatorID" json:"created_orders"`
    ModeratedOrders []ElectrOrders `gorm:"foreignKey:ModeratorID" json:"moderated_orders"`
}


func (Users) TableName() string {
    return "users"
}
