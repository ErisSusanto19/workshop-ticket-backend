package repository

import (
	"github.com/ErisSusanto19/workshop-ticket/model"
	"gorm.io/gorm"
)

// Interface
type WorkshopRepository interface {
	Save(workshop model.Workshop) (model.Workshop, error)
	FindAll() ([]model.Workshop, error)
	FindByID(id uint) (model.Workshop, error)
	Update(workshop model.Workshop) (model.Workshop, error)
	Delete(id uint) error
}

// Implementation
type workshopRepositoryImpl struct {
	db *gorm.DB
}

// Constructor of implementation
func NewWorkshopRepository(db *gorm.DB) WorkshopRepository {
	return &workshopRepositoryImpl{db: db}
}

// Methods of implementation
func (r *workshopRepositoryImpl) Save(workshop model.Workshop) (model.Workshop, error) {
	err := r.db.Create(&workshop).Error
	if err != nil {
		return workshop, err
	}

	return workshop, nil
}

func (r *workshopRepositoryImpl) FindAll() ([]model.Workshop, error) {
	var workshops []model.Workshop
	err := r.db.Find(&workshops).Error
	if err != nil {
		return workshops, err
	}

	return workshops, nil
}

func (r *workshopRepositoryImpl) FindByID(id uint) (model.Workshop, error) {
	var workshop model.Workshop
	err := r.db.First(&workshop, id).Error
	if err != nil {
		return workshop, err
	}

	return workshop, nil
}

func (r *workshopRepositoryImpl) Update(workshop model.Workshop) (model.Workshop, error) {
	err := r.db.Save(&workshop).Error
	if err != nil {
		return workshop, err
	}

	return workshop, nil
}

func (r *workshopRepositoryImpl) Delete(id uint) error {
	err := r.db.Delete(&model.Workshop{}, id).Error
	return err
}
