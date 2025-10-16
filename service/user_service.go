package service

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/ErisSusanto19/workshop-ticket/model"
	"github.com/ErisSusanto19/workshop-ticket/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// DTO (Data Transfer Object)
type RegisterUserInput struct {
	Name     string
	Email    string
	Password string
}

type LoginUserInput struct {
	Email    string
	Password string
}

// Interface
type UserService interface {
	RegisterUser(input RegisterUserInput) (model.User, error)
	LoginUser(input LoginUserInput) (string, error)
	GetUserProfile(id uint) (model.User, error)
}

// Implementation
type userServiceImpl struct {
	userRepository repository.UserRepository
}

// Constructor of implementation
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userServiceImpl{userRepo}
}

// Methods of implementation
func (s *userServiceImpl) RegisterUser(input RegisterUserInput) (model.User, error) {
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

func (s *userServiceImpl) LoginUser(input LoginUserInput) (string, error) {
	user, err := s.userRepository.FindByEmail(input.Email)
	if err != nil {
		return "", errors.New("Invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return "", errors.New("Invalid email or password")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role.Name,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	secretKey := os.Getenv("JWT_SECRET_KEY")

	signedToken, err := token.SignedString([]byte(secretKey))
	if err != nil {
		log.Printf("Error signing token: %v", err)
		return "", errors.New("Internal server error on token generation")
	}

	return signedToken, nil
}

func (r *userServiceImpl) GetUserProfile(id uint) (model.User, error) {
	user, err := r.userRepository.FindByID(id)
	if err != nil {
		return user, errors.New("User not found")
	}

	return user, nil
}
