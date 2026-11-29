package service

import (
	"codeproccessor/domain"
	"context"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	FindUser(username string) (*domain.User, error)
	CreateUser(username string, hashedPassword []byte) (*domain.User, error)
}

type UserService struct {
	repo   UserRepository
	appCtx context.Context
}

func NewUserService(repo UserRepository, appCtx context.Context) *UserService {
	return &UserService{repo: repo, appCtx: appCtx}
}

func (us *UserService) Register(authR domain.AuthRequest) (*domain.User, error) {
	user, err := us.repo.FindUser(authR.Name)
	if err == nil {
		slog.Info("user already exist", "id", user.Id, "username", user.Name)
		return nil, domain.ErrAlreadyRegistered
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(authR.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	user, err = us.repo.CreateUser(authR.Name, hashedPassword)
	if err != nil {
		return nil, err
	}
	slog.Info("user created", "id", user.Id, "username", user.Name)
	return user, nil
}

func (us *UserService) Login(authR domain.AuthRequest) (*domain.User, error) {
	user, err := us.repo.FindUser(authR.Name)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(
		user.HashedPass,
		[]byte(authR.Password),
	)
	if err != nil {
		slog.Info("invalid password for user", "id", user.Id, "username", user.Name)
		return nil, domain.ErrInvalidPassword
	}

	slog.Info("logged in user", "id", user.Id, "username", user.Name)
	return user, nil
}
