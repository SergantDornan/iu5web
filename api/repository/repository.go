package repository

import (
	"fmt"
	"log"
	"os"

	"electrolysis/api/ds"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

// NewRepository открывает подключение к базе Postgres
func NewRepository() (*Repository, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5433")
	user := getEnv("DB_USER", "root")
	pass := getEnv("DB_PASS", "root")
	dbname := getEnv("DB_NAME", "electrolysis")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, dbname,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// авто-миграция таблиц
	err = db.AutoMigrate(&ds.ElectrolysisCard{}, &ds.Order{})
	if err != nil {
		return nil, err
	}

	log.Println("✅ Connected to Postgres and migrated schema")

	return &Repository{db: db}, nil
}

// ====================== CRUD методы ======================



// Получить заказ по ID
// func (r *Repository) GetOrder(id uint) (*ds.Order, error) {
// 	var order ds.Order
// 	result := r.db.First(&order, id)
// 	if result.Error != nil {
// 		return nil, result.Error
// 	}
// 	return &order, nil
// }

// Логическое удаление заказа
func (r *Repository) LogicallyDeleteOrder(id uint) error {
	result := r.db.Model(&ds.Order{}).
		Where("id = ?", id).
		Update("deleted", true)
	return result.Error
}

// ====================== Вспомогательные ======================

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

// GetElectrCards возвращает все карточки
func (r *Repository) GetElectrCards() ([]ds.ElectrolysisCard, error) {
    var cards []ds.ElectrolysisCard
    result := r.db.Find(&cards)
    return cards, result.Error
}

// GetElectrCardsByTitle ищет по подстроке
func (r *Repository) GetElectrCardsByTitle(query string) ([]ds.ElectrolysisCard, error) {
    var cards []ds.ElectrolysisCard
    result := r.db.Where("title ILIKE ?", "%"+query+"%").Find(&cards)
    return cards, result.Error
}

// GetElectrCard возвращает одну карточку по id
func (r *Repository) GetElectrCard(id uint) (*ds.ElectrolysisCard, error) {
    var card ds.ElectrolysisCard
    result := r.db.First(&card, id)
    if result.Error != nil {
        return nil, result.Error
    }
    return &card, nil
}

// GetOrders возвращает все заявки
func (r *Repository) GetOrders() ([]ds.Order, error) {
    var orders []ds.Order
    result := r.db.Preload("ElectrCard").Find(&orders)
    return orders, result.Error
}

// GetOrder возвращает одну заявку по id
func (r *Repository) GetOrder(id uint) (*ds.Order, error) {
    var order ds.Order
    result := r.db.Preload("ElectrCard").First(&order, id)
    if result.Error != nil {
        return nil, result.Error
    }
    return &order, nil
}
