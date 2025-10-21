package repository

import (
   "RIP/internal/app/ds"
)

func (r *Repository) GetAllElectrolysis() ([]ds.Electrolysis, error) {
   var list []ds.Electrolysis
   err := r.db.Find(&list).Error
   return list, err
}

func (r *Repository) SearchElectrolysisByTitle(title string) ([]ds.Electrolysis, error) {
   var list []ds.Electrolysis
   err := r.db.Where("title ILIKE ?", "%"+title+"%").Find(&list).Error
   return list, err
}

func (r *Repository) GetElectrolysisByID(id int) (*ds.Electrolysis, error) {
   var e ds.Electrolysis
   err := r.db.First(&e, id).Error
   if err != nil {
      return nil, err
   }
   return &e, nil
}
