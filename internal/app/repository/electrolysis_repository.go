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
   "time"

   "github.com/minio/minio-go/v7"
   "gorm.io/gorm"
   "gorm.io/gorm/clause"
)

// GET /api/electrolysis - список электролизов с фильтрацией
// ОБНОВЛЕНО: добавлены minVolt и maxVolt
func (r *Repository) ElectrolysisList(title string, minVolt, maxVolt *float64) ([]ds.Electrolysis, int64, error) {
   var electrolysis []ds.Electrolysis
   var total int64

   query := r.db.Model(&ds.Electrolysis{})
   
   if title != "" {
      query = query.Where("title ILIKE ?", "%"+title+"%")
   }

   // --- Добавлена логика фильтрации ---
   if minVolt != nil {
       query = query.Where("base_voltage >= ?", *minVolt)
   }
   if maxVolt != nil {
       query = query.Where("base_voltage <= ?", *maxVolt)
   }
   // -----------------------------------

   if err := query.Count(&total).Error; err != nil {
      return nil, 0, err
   }

   electrolysisQuery := query.Order("id asc")
   if err := electrolysisQuery.Find(&electrolysis).Error; err != nil {
      return nil, 0, err
   }

   if electrolysis == nil {
      electrolysis = []ds.Electrolysis{}
   }

   return electrolysis, total, nil
}

// GET /api/electrolysis/:id - один электролиз
func (r *Repository) GetElectrolysisByID(id int) (*ds.Electrolysis, error) {
   var electrolysis ds.Electrolysis
   err := r.db.First(&electrolysis, id).Error
   if err != nil {
      return nil, err
   }
   return &electrolysis, nil
}

// POST /api/electrolysis - создание электролиза
func (r *Repository) CreateElectrolysis(electrolysis *ds.Electrolysis) error {
   return r.db.Create(electrolysis).Error
}

// PUT /api/electrolysis/:id - обновление электролиза
func (r *Repository) UpdateElectrolysis(id uint, req ds.ElectrolysisUpdateRequest) (*ds.Electrolysis, error) {
   var electrolysis ds.Electrolysis
   if err := r.db.First(&electrolysis, id).Error; err != nil {
      return nil, err
   }

   if req.Title != nil {
      electrolysis.Title = *req.Title
   }
   if req.Text != nil {
      electrolysis.Text = *req.Text
   }
   if req.BaseTime != nil {
      electrolysis.BaseTime = req.BaseTime
   }
   if req.BaseVoltage != nil {
      electrolysis.BaseVoltage = req.BaseVoltage
   }
   if req.MaterialCoefficient != nil {
      electrolysis.MaterialCoefficient = req.MaterialCoefficient
   }
   
   if err := r.db.Save(&electrolysis).Error; err != nil {
      return nil, err
   }

   return &electrolysis, nil
}

// DELETE /api/electrolysis/:id - удаление электролиза
func (r *Repository) DeleteElectrolysis(id uint) error {
   var electrolysis ds.Electrolysis
   var imageURLToDelete string

   err := r.db.Transaction(func(tx *gorm.DB) error {
      if err := tx.First(&electrolysis, id).Error; err != nil {
         return err
      }
      if electrolysis.ImageURL != nil {
         imageURLToDelete = *electrolysis.ImageURL
      }
      if err := tx.Delete(&ds.Electrolysis{}, id).Error; err != nil {
         return err
      }
      return nil
   })

   if err != nil {
      return err
   }

   if imageURLToDelete != "" {
      parsedURL, err := url.Parse(imageURLToDelete)
      if err != nil {
         log.Printf("ERROR: could not parse image URL for deletion: %v", err)
         return nil
      }

      objectName := strings.TrimPrefix(parsedURL.Path, fmt.Sprintf("/%s/", r.bucketName))

      err = r.minioClient.RemoveObject(context.Background(), r.bucketName, objectName, minio.RemoveObjectOptions{})
      if err != nil {
         log.Printf("ERROR: failed to delete object '%s' from MinIO: %v", objectName, err)
      }
   }

   return nil
}

// POST /api/order/draft/electrolysis/:electrolysis_id - добавление электролиза в черновик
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

// POST /api/electrolysis/:id/image - загрузка изображения электролиза
func (r *Repository) UploadElectrolysisImage(electrolysisID uint, fileHeader *multipart.FileHeader) (string, error) {
   var finalImageURL string
   err := r.db.Transaction(func(tx *gorm.DB) error {
      var electrolysis ds.Electrolysis
      if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&electrolysis, electrolysisID).Error; err != nil {
         return fmt.Errorf("electrolysis with id %d not found: %w", electrolysisID, err)
      }

      const imagePathPrefix = "Images/"

      if electrolysis.ImageURL != nil && *electrolysis.ImageURL != "" {
         oldImageURL, err := url.Parse(*electrolysis.ImageURL)
         if err == nil {
            oldObjectName := strings.TrimPrefix(oldImageURL.Path, fmt.Sprintf("/%s/", r.bucketName))
            r.minioClient.RemoveObject(context.Background(), r.bucketName, oldObjectName, minio.RemoveObjectOptions{})
         }
      }

      fileName := filepath.Base(fileHeader.Filename)
      objectName := imagePathPrefix + fileName

      file, err := fileHeader.Open()
      if err != nil {
         return err
      }
      defer file.Close()

      _, err = r.minioClient.PutObject(context.Background(), r.bucketName, objectName, file, fileHeader.Size, minio.PutObjectOptions{
         ContentType: fileHeader.Header.Get("Content-Type"),
      })

      if err != nil {
         return fmt.Errorf("failed to upload to minio: %w", err)
      }

      imageURL := fmt.Sprintf("http://%s/%s/%s", r.minioEndpoint, r.bucketName, objectName)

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
