package usecase

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/muflihunaf/cashloan-system/domain"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	Register(firstName, lastName, email, phone, password string) (*domain.User, error)
	Login(email, password string) (string, error)
	GetByID(id uint) (*domain.User, error)
	GetByUUID(uuid uuid.UUID) (*domain.User, error)
	List(limit, offset int) ([]domain.User, error)
	Update(user *domain.User) error
	Delete(id uint) error
	GetByRole(role domain.UserRole) ([]domain.User, error)
}

type userUsecase struct {
	repo      domain.UserRepository
	jwtSecret string
}

func NewUserUsecase(r domain.UserRepository, jwtSecret string) UserUsecase {
	return &userUsecase{repo: r, jwtSecret: jwtSecret}
}

func (u *userUsecase) Register(firstName, lastName, email, phone, password string) (*domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		Role:         domain.RoleCustomer,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := u.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (u *userUsecase) Login(email, password string) (string, error) {
	user, err := u.repo.GetByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if !user.IsActive {
		return "", errors.New("account is deactivated")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return "", err
	}
	return signed, nil
}

func (u *userUsecase) GetByID(id uint) (*domain.User, error) {
	return u.repo.GetByID(id)
}

func (u *userUsecase) GetByUUID(uuid uuid.UUID) (*domain.User, error) {
	return u.repo.GetByUUID(uuid)
}

func (u *userUsecase) List(limit, offset int) ([]domain.User, error) {
	return u.repo.List(limit, offset)
}

func (u *userUsecase) Update(user *domain.User) error {
	user.UpdatedAt = time.Now()
	return u.repo.Update(user)
}

func (u *userUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}

func (u *userUsecase) GetByRole(role domain.UserRole) ([]domain.User, error) {
	return u.repo.GetByRole(role)
}
