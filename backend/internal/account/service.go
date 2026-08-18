package account


import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("неверный логин или пароль")

type AccountService struct {
	repo AccountRepository
}

func NewAccountService(repo AccountRepository) *AccountService {
	return &AccountService{repo:repo}
}


func (s *AccountService) Register(ctx context.Context, username, email, password string) (int64, error) {
	if len(password) < 6 {
		return 0, errors.New("Пароль должен слишком короткий")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	user := &User{
		Username: username,
		Email: email,
		PasswordHash: string(hash),
	}

	return s.repo.CreateUser(ctx,user)
}


func (s *AccountService) Login(ctx context.Context, username, password string) (*User, error) {
	user , err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}


func (s *AccountService) GetByID(ctx context.Context, id int64) (*User, error) {	
	return s.repo.GetByID(ctx, id)
}
