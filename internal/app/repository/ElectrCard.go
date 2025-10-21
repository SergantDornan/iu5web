package repository

import (
   "RIP/internal/app/ds"
)

var electrolysisSelectColumns = []string{
   "id",
   "title",
   "text",
   "image_url",
   "image",
   "base_time",
   "base_voltage",
   "material_coefficient",
}

func (r *Repository) GetAllElectrolysis() ([]ds.Electrolysis, error) {
   var list []ds.Electrolysis
   err := r.db.
      Select(electrolysisSelectColumns).
      Find(&list).Error
   return list, err
}

func (r *Repository) SearchElectrolysisByTitle(title string) ([]ds.Electrolysis, error) {
   var list []ds.Electrolysis
   err := r.db.
      Select(electrolysisSelectColumns).
      Where("title ILIKE ?", "%"+title+"%").
      Find(&list).Error
   return list, err
}

func (r *Repository) GetElectrolysisByID(id int) (*ds.Electrolysis, error) {
   var e ds.Electrolysis
   err := r.db.
      Select(electrolysisSelectColumns).
      First(&e, id).Error
   if err != nil {
      return nil, err
   }
   return &e, nil
}
