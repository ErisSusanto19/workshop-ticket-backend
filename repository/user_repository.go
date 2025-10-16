package repository

import (
	"github.com/ErisSusanto19/workshop-ticket/model"
	"gorm.io/gorm"
)

// UserRepository adalah interface untuk operasi database User
type UserRepository interface {
	Save(user model.User) (model.User, error)
	FindByEmail(email string) (model.User, error)
	FindRoleByName(roleName string) (model.Role, error)
	FindByID(id uint) (model.User, error)
}

// userRepositoryImpl adalah implementasi konkret dari UserRepository
type userRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository adalah constructor untuk userRepositoryImpl
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{db}
}

// Method-method dari implementasi
func (r *userRepositoryImpl) Save(user model.User) (model.User, error) {
	err := r.db.Create(&user).Error
	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *userRepositoryImpl) FindByEmail(email string) (model.User, error) {
	var user model.User

	err := r.db.Where("email = ?", email).Preload("Role").First(&user).Error
	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *userRepositoryImpl) FindRoleByName(roleName string) (model.Role, error) {
	var role model.Role

	err := r.db.Where("name = ?", roleName).First(&role).Error
	if err != nil {
		return role, err
	}

	return role, nil
}

func (r *userRepositoryImpl) FindByID(id uint) (model.User, error) {
	var user model.User
	err := r.db.Where("id = ?", id).Preload("Role").First(&user).Error
	if err != nil {
		return user, err
	}

	return user, nil
}
