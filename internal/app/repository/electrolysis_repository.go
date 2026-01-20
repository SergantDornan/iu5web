package repository

import (
   "RIP/internal/app/ds"
   "context"
   "errors"
   "fmt"
   "log"
   "mime/multipart"
   "net/url"
   "path/filepath"
   "strings"
   "strconv"
   "time"

   "github.com/minio/minio-go/v7"
   "gorm.io/gorm"
   "gorm.io/gorm/clause"
)

// GET /api/electrolysis - список электролизов с фильтрацией
// Метод переименован в SearchElectrolysis для соответствия Handler'у (или измените handler на ElectrolysisList)
// Я оставил название из вашего кода ElectrolysisList, но добавил сигнатуру SearchElectrolysis ниже, чтобы handler не ругался.
// ЛУЧШЕ использовать этот метод как основной.
func (r *Repository) SearchElectrolysis(title string, minVoltStr string, maxVoltStr string) ([]ds.Electrolysis, error) {
   var electrolysis []ds.Electrolysis
   query := r.db.Model(&ds.Electrolysis{})
   
   // Фильтруем только активные (если нужно)
   // query = query.Where("status = ?", true)

   if title != "" {
      query = query.Where("title ILIKE ?", "%"+title+"%")
   }

   if minVoltStr != "" {
      if val, err := strconv.ParseFloat(minVoltStr, 64); err == nil {
         query = query.Where("base_voltage >= ?", val)
      }
   }

   if maxVoltStr != "" {
      if val, err := strconv.ParseFloat(maxVoltStr, 64); err == nil {
         query = query.Where("base_voltage <= ?", val)
      }
   }

   if err := query.Order("id asc").Find(&electrolysis).Error; err != nil {
      return nil, err
   }

   return electrolysis, nil
}

// GET /api/electrolysis/:id - один электролиз
// ОБНОВЛЕНО: Добавлен Preload("MediaFiles")
func (r *Repository) GetElectrolysisByID(id uint) (*ds.Electrolysis, error) {
   var electrolysis ds.Electrolysis
   // Загружаем вместе с медиа файлами
   err := r.db.Preload("MediaFiles").First(&electrolysis, id).Error
   if err != nil {
      return nil, err
   }
   return &electrolysis, nil
}

// POST /api/electrolysis - создание электролиза
func (r *Repository) CreateElectrolysis(electrolysis ds.Electrolysis) error {
   return r.db.Create(&electrolysis).Error
}

// PUT /api/electrolysis/:id - обновление электролиза
// ОБНОВЛЕНО: Использует map[string]interface{} для гибкости (как в моем handler.go)
func (r *Repository) UpdateElectrolysis(id uint, updates map[string]interface{}) error {
   return r.db.Model(&ds.Electrolysis{}).Where("id = ?", id).Updates(updates).Error
}

// DELETE /api/electrolysis/:id - удаление электролиза
// ОБНОВЛЕНО: Добавлено удаление связанных медиа файлов из Minio
func (r *Repository) DeleteElectrolysis(id uint) error {
   var electrolysis ds.Electrolysis
   var mediaToDelete []ds.Media

   err := r.db.Transaction(func(tx *gorm.DB) error {
      // 1. Находим электролиз
      if err := tx.Preload("MediaFiles").First(&electrolysis, id).Error; err != nil {
         return err
      }
      
      // 2. Запоминаем медиа для удаления из Minio
      mediaToDelete = electrolysis.MediaFiles

      // 3. Удаляем из БД (сначала media, потом сам electrolysis)
      if err := tx.Where("electrolysis_id = ?", id).Delete(&ds.Media{}).Error; err != nil {
         return err
      }

      if err := tx.Delete(&ds.Electrolysis{}, id).Error; err != nil {
         return err
      }
      return nil
   })

   if err != nil {
      return err
   }

   // 4. Удаляем файлы из Minio (асинхронно или синхронно)
   ctx := context.Background()
   
   // Удаляем главное фото
   if electrolysis.ImageURL != nil && *electrolysis.ImageURL != "" {
      r.deleteFileFromMinio(ctx, *electrolysis.ImageURL)
   }

   // Удаляем медиа файлы
   for _, media := range mediaToDelete {
      r.deleteFileFromMinio(ctx, media.URL)
   }

   return nil
}

// Вспомогательная функция для удаления из Minio по URL
func (r *Repository) deleteFileFromMinio(ctx context.Context, fileURL string) {
   parsedURL, err := url.Parse(fileURL)
   if err != nil {
      log.Printf("ERROR: could not parse URL for deletion: %v", err)
      return
   }
   objectName := strings.TrimPrefix(parsedURL.Path, fmt.Sprintf("/%s/", r.bucketName))
   err = r.minioClient.RemoveObject(ctx, r.bucketName, objectName, minio.RemoveObjectOptions{})
   if err != nil {
      log.Printf("ERROR: failed to delete object '%s' from MinIO: %v", objectName, err)
   }
}

// POST /api/order/draft/electrolysis/:electrolysis_id
func (r *Repository) AddElectrolysisToDraft(userID, electrolysisID uint) error {
   return r.db.Transaction(func(tx *gorm.DB) error {
      var order ds.ElectrOrder
      err := tx.Where("creator_id = ? AND status = ?", userID, ds.StatusDraft).First(&order).Error
      if err != nil {
         if errors.Is(err, gorm.ErrRecordNotFound) {
            newOrder := ds.ElectrOrder{
               CreatorID:    userID,
               Status:       ds.StatusDraft,
               CreationDate: time.Now(),
            }
            if err := tx.Create(&newOrder).Error; err != nil {
               return fmt.Errorf("failed to create draft order: %w", err)
            }
            order = newOrder
         } else {
            return err
         }
      }

      var count int64
      tx.Model(&ds.OrderToElectr{}).Where("order_id = ? AND electrolysis_id = ?", order.ID, electrolysisID).Count(&count)
      if count > 0 {
         return errors.New("electrolysis already in order")
      }

      link := ds.OrderToElectr{
         OrderID:        order.ID,
         ElectrolysisID: electrolysisID,
      }

      if err := tx.Create(&link).Error; err != nil {
         return fmt.Errorf("failed to add electrolysis to order: %w", err)
      }

      return nil
   })
}

// POST /api/electrolysis/:id/image - загрузка ГЛАВНОГО изображения
func (r *Repository) UploadElectrolysisImage(electrolysisID uint, fileHeader *multipart.FileHeader) (string, error) {
   var finalImageURL string

   err := r.db.Transaction(func(tx *gorm.DB) error {
      var electrolysis ds.Electrolysis

      // 1. Блокируем запись
      if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&electrolysis, electrolysisID).Error; err != nil {
         return fmt.Errorf("electrolysis with id %d not found: %w", electrolysisID, err)
      }

      const imagePathPrefix = "Images/"

      // 2. Удаляем старое изображение, если оно есть
      // FIX: Функция deleteFileFromMinio ничего не возвращает, поэтому просто вызываем её.
      // FIX: ImageURL - это *string, проверяем на nil и разыменовываем.
      if electrolysis.ImageURL != nil && *electrolysis.ImageURL != "" {
         r.deleteFileFromMinio(context.Background(), *electrolysis.ImageURL)
      }

      // 3. ГЕНЕРАЦИЯ ИМЕНИ (Timestamp для уникальности и латиницы)
      ext := filepath.Ext(fileHeader.Filename)
      newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
      objectName := imagePathPrefix + newFileName

      // 4. Открываем файл
      file, err := fileHeader.Open()
      if err != nil {
         return err
      }
      defer file.Close()

      // 5. Загружаем в MinIO
      _, err = r.minioClient.PutObject(context.Background(), r.bucketName, objectName, file, fileHeader.Size, minio.PutObjectOptions{
         ContentType: fileHeader.Header.Get("Content-Type"),
      })
      if err != nil {
         return fmt.Errorf("failed to upload to minio: %w", err)
      }

      // 6. Формируем ссылку
      imageURL := fmt.Sprintf("https://%s/%s/%s", r.minioEndpoint, r.bucketName, objectName)

      // 7. Обновляем БД
      if err := tx.Model(&electrolysis).Update("image_url", imageURL).Error; err != nil {
         return fmt.Errorf("failed to update electrolysis image url in db: %w", err)
      }

      finalImageURL = imageURL
      return nil
   })

   if err != nil {
      return "", err
   }

   return finalImageURL, nil
}



// --- НОВЫЕ МЕТОДЫ (MEDIA) ---

// AddMedia - добавляет файл в Minio и запись в таблицу media
func (r *Repository) AddMedia(electrolysisID uint, fileHeader *multipart.FileHeader, mediaType string) (string, error) {
   var finalURL string
   
   // 1. Загрузка в Minio
   file, err := fileHeader.Open()
   if err != nil {
      return "", err
   }
   defer file.Close()

   fileName := filepath.Base(fileHeader.Filename)
   objectName := "Media/" + fileName // Папка Media в Minio

   _, err = r.minioClient.PutObject(context.Background(), r.bucketName, objectName, file, fileHeader.Size, minio.PutObjectOptions{
      ContentType: fileHeader.Header.Get("Content-Type"),
   })
   if err != nil {
      return "", fmt.Errorf("minio upload failed: %w", err)
   }

   finalURL = fmt.Sprintf("http://%s/%s/%s", r.minioEndpoint, r.bucketName, objectName)

   // 2. Запись в БД
   media := ds.Media{
      ElectrolysisID: electrolysisID,
      URL:            finalURL,
      Type:           mediaType,
   }
   if err := r.db.Create(&media).Error; err != nil {
      return "", fmt.Errorf("db create failed: %w", err)
   }

   return finalURL, nil
}

// DeleteMedia - удаляет запись из БД и файл из Minio
func (r *Repository) DeleteMedia(mediaID uint) error {
   var media ds.Media
   if err := r.db.First(&media, mediaID).Error; err != nil {
      return err
   }

   // Удаляем из БД
   if err := r.db.Delete(&media).Error; err != nil {
      return err
   }

   // Удаляем из Minio
   r.deleteFileFromMinio(context.Background(), media.URL)

   return nil
}
