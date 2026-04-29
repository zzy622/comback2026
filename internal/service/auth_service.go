package service

import (
	"errors"

	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"

	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepo
}

func NewAuthService(userRepo *repository.UserRepo) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(username, password, nickname string) (*model.User, error) {
	// 检查用户名是否已存在
	existing, err := s.userRepo.FindByUsername(username)
	if err == nil && existing != nil {
		return nil, errors.New("username already exists")
	}

	user := &model.User{
		Username: username,
		Password: password, // 明文存储，不加密
		Nickname: nickname,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(username, password string) (*model.User, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// 明文比对
	if user.Password != password {
		return nil, errors.New("wrong password")
	}
	return user, nil
}

func (s *AuthService) GetProfile(userID string) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}

func (s *AuthService) SetRole(userID, role string) error {
	validRoles := map[string]bool{"ELDER": true, "NORMAL": true, "CHILD": true}
	if !validRoles[role] {
		return errors.New("invalid role")
	}
	return s.userRepo.UpdateRole(userID, role)
}

func (s *AuthService) UpdateNickname(userID, nickname string) error {
	if nickname == "" {
		return errors.New("nickname cannot be empty")
	}
	return s.userRepo.UpdateNickname(userID, nickname)
}

func (s *AuthService) UpdateProfile(userID string, updates map[string]interface{}) error {
	return s.userRepo.UpdateFields(userID, updates)
}
