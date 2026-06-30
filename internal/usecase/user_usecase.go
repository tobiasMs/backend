package usecase

import (
	"backend/internal/domain"
	"backend/pkg/bcrypt"
	"backend/pkg/jwt"
	"errors"
)

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(userRepo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{userRepo: userRepo}
}

func (u *userUsecase) Register(req *domain.RegisterRequest) (*domain.User, error) {
	hashedPassword, err := bcrypt.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     req.Role,
	}

	err = u.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *userUsecase) Login(req *domain.LoginRequest) (*domain.LoginResponse, error) {
	user, err := u.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("email atau password salah")
	}

	if !bcrypt.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("email atau password salah")
	}

	token, err := jwt.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (u *userUsecase) GetProfile(id uint) (*domain.User, error) {
	return u.userRepo.GetByID(id)
}

func (u *userUsecase) GetAll() ([]domain.User, error) {
	return u.userRepo.GetAll()
}
