package service

import (
	"errors"
	"time"

	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/ErisSusanto19/workshop-ticket/repository"
	"gorm.io/gorm"
)

// DTO service layer
type CreateWorkshopInput struct {
	Name        string
	Description string
	Quota       int
	Price       float64
	StartTime   time.Time
	EndTime     time.Time
}

type UpdateWorkshopInput struct {
	Name        *string    `json:"name"`
	Description *string    `json:"description"`
	Quota       *int       `json:"quota"`
	Price       *float64   `json:"price"`
	StartTime   *time.Time `json:"startTime"`
	EndTime     *time.Time `json:"endTime"`
}

// Interface
type WorkshopService interface {
	CreateWorkshop(input CreateWorkshopInput) (model.Workshop, error)
	GetAllWorkshops() ([]model.Workshop, error)
	GetWorkshopeByID(id uint) (model.Workshop, error)
	UpdateWorkshop(id uint, input UpdateWorkshopInput) (model.Workshop, error)
	DeleteteWorkshop(id uint) error
}

// Implementation
type workshopServiceImpl struct {
	workshopRepository repository.WorkshopRepository
}

// Constructor of implentation
func NewWorkshopService(workshopRepository repository.WorkshopRepository) WorkshopService {
	return &workshopServiceImpl{workshopRepository: workshopRepository}
}

// Methods of implementation
func (s *workshopServiceImpl) CreateWorkshop(input CreateWorkshopInput) (model.Workshop, error) {
	workshop := model.Workshop{
		Name:        input.Name,
		Description: input.Description,
		Quota:       input.Quota,
		Price:       input.Price,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
	}

	newWorkshop, err := s.workshopRepository.Save(workshop)
	if err != nil {
		return model.Workshop{}, errors.New("Failed to save workshop")
	}

	return newWorkshop, nil
}

func (s *workshopServiceImpl) GetAllWorkshops() ([]model.Workshop, error) {
	workshops, err := s.workshopRepository.FindAll()
	if err != nil {
		return []model.Workshop{}, errors.New("Failed to retrieve workshops")
	}

	return workshops, nil
}

func (s *workshopServiceImpl) GetWorkshopeByID(id uint) (model.Workshop, error) {
	workshop, err := s.workshopRepository.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return workshop, errors.New("Workshop not found")
		}
		return workshop, err
	}

	return workshop, nil
}

func (s *workshopServiceImpl) UpdateWorkshop(id uint, input UpdateWorkshopInput) (model.Workshop, error) {
	existingWorkshop, err := s.workshopRepository.FindByID(id)
	if err != nil {
		return model.Workshop{}, errors.New("Workshop not found")
	}

	if input.Name != nil {
		existingWorkshop.Name = *input.Name
	}

	if input.Description != nil {
		existingWorkshop.Description = *input.Description
	}

	if input.Quota != nil {
		existingWorkshop.Quota = *input.Quota
	}

	if input.Price != nil {
		existingWorkshop.Price = *input.Price
	}

	if input.StartTime != nil {
		existingWorkshop.StartTime = *input.StartTime
	}

	if input.EndTime != nil {
		existingWorkshop.EndTime = *input.EndTime
	}

	updatedWorkshop, err := s.workshopRepository.Update(existingWorkshop)
	if err != nil {
		return updatedWorkshop, errors.New("Failed to update workshop")
	}

	return updatedWorkshop, nil
}

func (s *workshopServiceImpl) DeleteteWorkshop(id uint) error {
	_, err := s.workshopRepository.FindByID(id)
	if err != nil {
		return errors.New("Workshop not found")
	}

	return s.workshopRepository.Delete(id)
}
