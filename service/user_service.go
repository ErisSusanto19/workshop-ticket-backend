package service

import (
	"errors"
	"log"

	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/ErisSusanto19/workshop-ticket/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// DTO (Data Transfer Object)
type RegisterUserInput struct {
	Name     string
	Email    string
	Password string
}

type UserService interface {
	RegisterInput(input RegisterUserInput) (model.User, error)
}

type userServiceImpl struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userServiceImpl{userRepo}
}

func (s *userServiceImpl) RegisterInput(input RegisterUserInput) (model.User, error) {
	_, err := s.userRepository.FindByEmail(input.Email)
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			log.Printf("Internal server error on FindByEmail: %v", err)
			return model.User{}, errors.New("internal server error")
		}
	} else {
		return model.User{}, errors.New("Email already registered")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return model.User{}, errors.New("Internal server error")
	}

	memberRole, err := s.userRepository.FindRoleByName("MEMBER")
	if err != nil {
		log.Printf("Error finding MEMBER role: %v", err)
		return model.User{}, errors.New("Internal server error on role assignment")
	}

	newUser := model.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(passwordHash),
		RoleID:   memberRole.ID,
	}

	createdUser, err := s.userRepository.Save(newUser)
	if err != nil {
		log.Printf("Error saving user: %v", err)
		return model.User{}, errors.New("Failed to save user")
	}

	completeUser, err := s.userRepository.FindByEmail(createdUser.Email)
	if err != nil {
		log.Printf("Error fetching complete user data: %v", err)
		return model.User{}, errors.New("failed to fetch user data after creation")
	}

	return completeUser, nil
}
