package services

import (
	"encoding/json"
	"fmt"
	"go-redis-login/dtos"
	"go-redis-login/initializers"
	"go-redis-login/models"
	"go-redis-login/utils"

	"github.com/redis/go-redis/v9"
)

type AuthService struct{}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) GetByUsername(username string) (*models.User, error) {
	key := fmt.Sprintf("login_%s", username)

	val, err := initializers.RedisClient.Get(initializers.Ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	user := models.User{}
	err = json.Unmarshal([]byte(val), &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *AuthService) SetUsername(key string, value string) error {
	// no expire for this case
	err := initializers.RedisClient.Set(initializers.Ctx, key, value, 0).Err()

	return err
}

func (s *AuthService) Register(req dtos.RegisterReq) (*models.User, error) {
	user, err := s.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	} else if user != nil {
		return nil, fmt.Errorf("USER EXISTS")
	}

	password := utils.HashPassword(req.Password)
	newUser := models.User{
		Realname: req.Realname,
		Password: password,
		Email:    req.Email,
	}
	userData, err := json.Marshal(newUser)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("login_%s", req.Username)
	err = s.SetUsername(key, string(userData))
	if err != nil {
		return nil, err
	}

	return &newUser, nil
}

func (s *AuthService) Login(req dtos.LoginReq) (*models.User, error) {
	user, err := s.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	} else if user == nil {
		return nil, fmt.Errorf("USER DOES NOT EXISTS")
	}

	isMatch := utils.ComparePasswords(req.Password, user.Password)
	if !isMatch {
		return nil, fmt.Errorf("PASSWORD INCORRECT")
	}

	return user, nil
}
