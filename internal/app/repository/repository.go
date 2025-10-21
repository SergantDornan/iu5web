package repository

import (
      "context"
   "log"

   "github.com/minio/minio-go/v7"
   "github.com/minio/minio-go/v7/pkg/credentials"
   "errors"
   "time"

   "RIP/internal/app/ds"

   "gorm.io/driver/postgres"
   "gorm.io/gorm"
)

var minioClient *minio.Client


type Repository struct {
   db *gorm.DB
}

func New(dsn string) (*Repository, error) {
   db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
   if err != nil {
      return nil, err
   }
   return &Repository{
      db: db,
   }, nil
}

// --- Electrolysis ---
func (r *Repository) CreateElectrolysis(e *ds.Electrolysis) error {
   return r.db.Create(e).Error
}

func (r *Repository) UpdateElectrolysis(e *ds.Electrolysis) error {
   return r.db.Save(e).Error
}




// Только БД-удаление записи; удаление файла изображения выполняется на уровне хендлера вместе с Minio
func (r *Repository) DeleteElectrolysisDB(id uint) error {
   return r.db.Delete(&ds.Electrolysis{}, id).Error
}

// Список заявок: исключить удалён/черновик, фильтр по formation_date и статусу
func (r *Repository) GetOrdersFiltered(status, dateFrom, dateTo string) ([]ds.ElectrOrders, error) {
   var orders []ds.ElectrOrders
   q := r.db.Model(&ds.ElectrOrders{}).
      Where("status NOT IN (?, ?)", ds.StatusDeleted, ds.StatusDraft)

   if status != "" {
      q = q.Where("status = ?", status)
   }
   if dateFrom != "" {
      q = q.Where("formation_date >= ?", dateFrom)
   }
   if dateTo != "" {
      q = q.Where("formation_date <= ?", dateTo)
   }
   err := q.Preload("Creator").Preload("Moderator").Preload("ElectrLink.Electrolysis").
      Find(&orders).Error
   return orders, err
}

// Обновление только доменных полей заявки (системные поля защищены)
func (r *Repository) UpdateOrderDomainFields(id uint, patch map[string]interface{}) error {
   // Защитим системные поля от изменения
   delete(patch, "id")
   delete(patch, "status")
   delete(patch, "creator_id")
   delete(patch, "moderator_id")
   delete(patch, "creation_date")
   delete(patch, "formation_date")
   delete(patch, "completion_date")
   delete(patch, "calculated_value")

   return r.db.Model(&ds.ElectrOrders{}).Where("id = ?", id).Updates(patch).Error
}

func (r *Repository) SubmitOrder(id uint) error {
   // Разрешено только для черновика и не пустой заявки
   var order ds.ElectrOrders
   if err := r.db.Preload("ElectrLink").First(&order, id).Error; err != nil {
      return err
   }
   if order.Status != ds.StatusDraft || len(order.ElectrLink) == 0 {
      return gorm.ErrInvalidData
   }
   // Проверки обязательных полей домена при формировании по вашей теме можно добавить здесь (пример)
   now := time.Now()
   return r.db.Model(&ds.ElectrOrders{}).Where("id = ?", id).Updates(map[string]interface{}{
      "status":         ds.StatusFormed,
      "formation_date": now,
   }).Error
}

func (r *Repository) CompleteOrder(id uint, moderatorID uint) error {
   // Разрешено только из сформированной
   var order ds.ElectrOrders
   if err := r.db.Preload("ElectrLink.Electrolysis").First(&order, id).Error; err != nil {
      return err
   }
   if order.Status != ds.StatusFormed {
      return gorm.ErrInvalidData
   }
   // Пример расчёта по формуле из ЛР-2: сумма (material_coefficient * base_time)
   var sum float64
   for _, l := range order.ElectrLink {
      if l.Electrolysis.MaterialCoefficient != nil && l.Electrolysis.BaseTime != nil {
         sum += (*l.Electrolysis.MaterialCoefficient) * float64(*l.Electrolysis.BaseTime)
      }
   }
   now := time.Now()
   return r.db.Model(&ds.ElectrOrders{}).Where("id = ?", id).Updates(map[string]interface{}{
      "status":           ds.StatusCompleted,
      "moderator_id":     moderatorID,
      "completion_date":  now,
      "calculated_value": sum,
   }).Error
}

func (r *Repository) RejectOrder(id uint, moderatorID uint) error {
   var order ds.ElectrOrders
   if err := r.db.First(&order, id).Error; err != nil {
      return err
   }
   if order.Status != ds.StatusFormed {
      return gorm.ErrInvalidData
   }
   now := time.Now()
   return r.db.Model(&ds.ElectrOrders{}).Where("id = ?", id).Updates(map[string]interface{}{
      "status":          ds.StatusRejected,
      "moderator_id":    moderatorID,
      "completion_date": now,
   }).Error
}

// --- OrderToElectr (м-м) без PK: по паре ключей ---
func (r *Repository) UpdateOrderToElectrByPair(orderID, electrID uint, patch map[string]interface{}) error {
   delete(patch, "id")
   delete(patch, "order_id")
   delete(patch, "electrolysis_id")
   return r.db.Model(&ds.OrderToElectr{}).
      Where("order_id = ? AND electrolysis_id = ?", orderID, electrID).
      Updates(patch).Error
}

func (r *Repository) DeleteOrderToElectrByPair(orderID, electrID uint) error {
   return r.db.Where("order_id = ? AND electrolysis_id = ?", orderID, electrID).
      Delete(&ds.OrderToElectr{}).Error
}

// --- Users ---
func (r *Repository) RegisterUser(u *ds.Users) error {
   return r.db.Create(u).Error
}

func (r *Repository) UpdateUser(id uint, patch map[string]interface{}) error {
   delete(patch, "id")
   delete(patch, "is_moderator")
   return r.db.Model(&ds.Users{}).Where("id = ?", id).Updates(patch).Error
}

func (r *Repository) GetUserByID(id uint) (*ds.Users, error) {
   var u ds.Users
   if err := r.db.First(&u, id).Error; err != nil {
      return nil, err
   }
   return &u, nil
}

// --- Helpers ---
func (r *Repository) CountDraftItems(orderID uint) (int64, error) {
   var cnt int64
   err := r.db.Model(&ds.OrderToElectr{}).Where("order_id = ?", orderID).Count(&cnt).Error
   return cnt, err
}

func (r *Repository) EnsureDraftOrder(userID uint) (*ds.ElectrOrders, error) {
   if o, err := r.GetDraftOrder(userID); err == nil && o != nil {
      return o, nil
   }
   now := time.Now()
   o := &ds.ElectrOrders{
      Status:       ds.StatusDraft,
      CreationDate: now,
      CreatorID:    userID,
   }
   if err := r.CreateOrder(o); err != nil {
      return nil, err
   }
   return o, nil
}

// Предполагается, что у вас есть инициализированный клиент Minio
// и определены bucket'ы в файле, где находится InitMinio

// SaveElectrolysisImage сохраняет изображение в Minio и возвращает URL
func (r *Repository) SaveElectrolysisImage(rec *ds.Electrolysis, fileName string, data []byte) (string, error) {
   // Здесь должна быть ваша логика загрузки файла в Minio
   // Например:
   // objectName := fmt.Sprintf("electrolysis/%d/%s", rec.ID, fileName)
   // _, err := minioClient.PutObject(context.Background(), "your-bucket-name", objectName, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{})
   // if err != nil {
   //    return "", err
   // }
   // return fmt.Sprintf("http://localhost:9000/your-bucket-name/%s", objectName), nil

   // Временная заглушка
   return "http://localhost:9000/images/placeholder.png", nil
}

// DeleteObjectIfExists удаляет объект из Minio, если он существует
func (r *Repository) DeleteObjectIfExists(imageURL string) error {
   // Здесь должна быть ваша логика удаления объекта из Minio по URL
   // Например, извлечь имя объекта из URL и вызвать minioClient.RemoveObject

   // Временная заглушка
   return nil
}

// Добавьте этот код в repository.go

func (r *Repository) UpdateOrderToElectr(input *ds.OrderToElectr) error {
   return r.db.Save(input).Error
}

func (r *Repository) DeleteOrderToElectr(id uint) error {
   return r.db.Delete(&ds.OrderToElectr{}, id).Error
}

// InitMinio инициализирует клиент Minio и создает bucket, если он не существует.
func InitMinio() error {
    ctx := context.Background()
    // Параметры для подключения к Minio. 
    // Рекомендуется вынести их в переменные окружения (.env).
    endpoint := "localhost:9000"
    
    accessKeyID := "minioadmin"
    secretAccessKey := "minioadmin123"
    useSSL := false
    bucketName := "images" // Название вашего bucket

    // Инициализация клиента
    var err error
    minioClient, err = minio.New(endpoint, &minio.Options{
        Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
        Secure: useSSL,
    })
    if err != nil {
        log.Printf("Ошибка инициализации Minio: %s", err)
        return err
    }

    log.Println("Клиент Minio успешно инициализирован.")

    // Проверка существования bucket и его создание при необходимости
    exists, err := minioClient.BucketExists(ctx, bucketName)
    if err != nil {
        return err
    }
    if !exists {
        err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
        if err != nil {
            return err
        }
        log.Printf("Bucket '%s' успешно создан.", bucketName)
        
        // Установка политики для публичного доступа к чтению объектов
        policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + bucketName + `/*"]}]}`
        err = minioClient.SetBucketPolicy(ctx, bucketName, policy)
        if err != nil {
            return err
        }
        log.Printf("Политика для bucket '%s' успешно установлена.", bucketName)
    }

    return nil
}


var ErrNotFound = gorm.ErrRecordNotFound
var ErrInvalid = gorm.ErrInvalidData
var ErrForbidden = errors.New("forbidden")
