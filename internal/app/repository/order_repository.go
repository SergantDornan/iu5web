package repository

import (
	"RIP/internal/app/ds"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// GET /api/order/cart - иконка корзины
func (r *Repository) GetDraftOrder(userID uint) (*ds.ElectrOrder, error) {
	var order ds.ElectrOrder
	err := r.db.Where("creator_id = ? AND status = ?", userID, ds.StatusDraft).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GET /api/order/:id - одна заявка с электролизами
func (r *Repository) GetOrderWithElectrolysis(orderID uint) (*ds.ElectrOrder, error) {
	var order ds.ElectrOrder
	err := r.db.Preload("ElectrLink.Electrolysis").Preload("Creator").Preload("Moderator").First(&order, orderID).Error
	if err != nil {
		return nil, err
	}

	if order.Status == ds.StatusDeleted {
		return nil, errors.New("order page not found or has been deleted")
	}

	return &order, nil
}

// GET /api/order - список заявок с фильтрацией
func (r *Repository) OrderListFiltered(userID uint, isModerator bool, status, from, to string) ([]ds.ElectrOrderDTO, error) {
    var orderList []ds.ElectrOrder
    query := r.db.Preload("Creator").Preload("Moderator").Preload("ElectrLink")

    query = query.Where("status != ? AND status != ?", ds.StatusDeleted, ds.StatusDraft)

    if !isModerator {
        query = query.Where("creator_id = ?", userID)
    }

    if status != "" {
        if statusInt, err := strconv.Atoi(status); err == nil {
            query = query.Where("status = ?", statusInt)
        }
    }

    if from != "" {
        if fromTime, err := time.Parse("2006-01-02", from); err == nil {
            query = query.Where("formation_date >= ?", fromTime)
        }
    }

    if to != "" {
        if toTime, err := time.Parse("2006-01-02", to); err == nil {
            toTime = toTime.Add(24 * time.Hour)
            query = query.Where("formation_date <= ?", toTime)
        }
    }

    if err := query.Find(&orderList).Error; err != nil {
        return nil, err
    }

    var result []ds.ElectrOrderDTO
    for _, order := range orderList {
        // --- ИСПРАВЛЕННАЯ ЛОГИКА (работает с указателем) ---
        calcCount := 0
        if order.CalculatedValue != nil && *order.CalculatedValue > 0.0001 {
            calcCount = 1
        }
        // ---------------------------------------------------

        dto := ds.ElectrOrderDTO{
            ID:                order.ID,
            Status:            order.Status,
            CreationDate:      order.CreationDate,
            CreatorID:         order.CreatorID,
            ModeratorID:       nil,
            FormationDate:     order.FormationDate,
            CompletionDate:    order.CompletionDate,
            Email:             order.Email,
            Charge:            order.Charge,
            Temperature:       order.Temperature,
            ElectrolysisTime:  order.ElectrolysisTime,
            Voltage:           order.Voltage,
            AcidicSolution:    order.AcidicSolution,
            Stirring:          order.Stirring,
            ElectrodeDistance: order.ElectrodeDistance,
            CalculatedValue:   order.CalculatedValue,
            CalculatedCount:   calcCount, // Теперь поле есть в DTO
        }

        if order.ModeratorID != nil {
            dto.ModeratorID = &order.Moderator.ID
        }
        result = append(result, dto)
    }
    return result, nil
}



// PUT /api/order/:id - изменение полей заявки
func (r *Repository) UpdateOrderUserFields(id uint, req ds.ElectrOrderUpdateRequest) error {
	updates := make(map[string]interface{})

	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.Charge != nil {
		updates["charge"] = *req.Charge
	}
	if req.Temperature != nil {
		updates["temperature"] = *req.Temperature
	}
	if req.ElectrolysisTime != nil {
		updates["electrolysis_time"] = *req.ElectrolysisTime
	}
	if req.Voltage != nil {
		updates["voltage"] = *req.Voltage
	}
	if req.AcidicSolution != nil {
		updates["acidic_solution"] = *req.AcidicSolution
	}
	if req.Stirring != nil {
		updates["stirring"] = *req.Stirring
	}
	if req.ElectrodeDistance != nil {
		updates["electrode_distance"] = *req.ElectrodeDistance
	}

	if len(updates) == 0 {
		return nil
	}

	return r.db.Model(&ds.ElectrOrder{}).Where("id = ?", id).Updates(updates).Error
}

// PUT /api/order/:id/form - сформировать заявку
func (r *Repository) FormOrder(id uint, creatorID uint) error {
	var order ds.ElectrOrder
	if err := r.db.First(&order, id).Error; err != nil {
		return err
	}

	if order.CreatorID != creatorID {
		return errors.New("only creator can form order")
	}

	if order.Status != ds.StatusDraft {
		return errors.New("only draft order can be formed")
	}

	var count int64
	if err := r.db.Model(&ds.OrderToElectr{}).Where("order_id = ?", id).Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		return errors.New("order cannot be formed without electrolysis")
	}

	now := time.Now()
	return r.db.Model(&order).Updates(map[string]interface{}{
		"status":         ds.StatusFormed,
		"formation_date": now,
	}).Error
}

// PUT /api/order/:id/resolve - завершить/отклонить заявку
func (r *Repository) ResolveOrder(id uint, moderatorID uint, action string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		var order ds.ElectrOrder
		// Preload убран, так как расчеты теперь асинхронные
		if err := tx.First(&order, id).Error; err != nil {
			return err
		}

		if order.Status != ds.StatusFormed {
			return errors.New("only formed order can be resolved")
		}

		now := time.Now()
		updates := map[string]interface{}{
			"moderator_id":   moderatorID,
			"completion_date": now,
		}

		switch action {
		case "complete":
			{
				updates["status"] = ds.StatusCompleted
				// !!! РАСЧЕТ УБРАН: теперь это делает Django !!!
				// Поле calculated_value будет обновлено позже через callback
			}
		case "reject":
			{
				updates["status"] = ds.StatusRejected
			}
		default:
			{
				return errors.New("invalid action, must be 'complete' or 'reject'")
			}
		}

		if err := tx.Model(&order).Updates(updates).Error; err != nil {
			return err
		}

		return nil
	})
}

// !!! НОВЫЙ МЕТОД ДЛЯ CALLBACK !!!
func (r *Repository) UpdateCalculatedValue(orderID uint, value float64) error {
	return r.db.Model(&ds.ElectrOrder{}).Where("id = ?", orderID).Update("calculated_value", value).Error
}

// DELETE /api/order/:id - удаление заявки
func (r *Repository) LogicallyDeleteOrder(orderID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var order ds.ElectrOrder

		if err := tx.First(&order, orderID).Error; err != nil {
			return err
		}

		updates := map[string]interface{}{
			"status":          ds.StatusDeleted,
			"formation_date":  time.Now(),
		}

		if err := tx.Model(&ds.ElectrOrder{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
			return err
		}

		return nil
	})
}

// DELETE /api/order/:id/electrolysis/:electrolysis_id - удаление электролиза из заявки
func (r *Repository) RemoveElectrolysisFromOrder(orderID, electrolysisID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		result := tx.Where("order_id = ? AND electrolysis_id = ?", orderID, electrolysisID).Delete(&ds.OrderToElectr{})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("electrolysis not found in this order")
		}

		var remainingCount int64
		if err := tx.Model(&ds.OrderToElectr{}).Where("order_id = ?", orderID).Count(&remainingCount).Error; err != nil {
			return err
		}

		if remainingCount == 0 {
			updates := map[string]interface{}{
				"status":         ds.StatusDeleted,
				"formation_date": time.Now(),
			}
			if err := tx.Model(&ds.ElectrOrder{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// PUT /api/order/:id/electrolysis/:electrolysis_id - изменение м-м связи
func (r *Repository) UpdateMM(orderID, electrolysisID uint, updateData ds.OrderToElectr) error {
	var link ds.OrderToElectr
	if err := r.db.Where("order_id = ? AND electrolysis_id = ?", orderID, electrolysisID).First(&link).Error; err != nil {
		return err
	}

	updates := make(map[string]interface{})
	if updateData.Description != nil {
		updates["description"] = *updateData.Description
	}
	if updateData.Quantity != nil {
		updates["quantity"] = *updateData.Quantity
	}
	if updateData.SortOrder != nil {
		updates["sort_order"] = *updateData.SortOrder
	}
	if updateData.IsPrimary != nil {
		updates["is_primary"] = *updateData.IsPrimary
	}

	if len(updates) == 0 {
		return nil
	}

	return r.db.Model(&link).Updates(updates).Error
}
