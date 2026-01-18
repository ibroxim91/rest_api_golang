package services

import (
    "errors"
    "time"
    "golang.org/x/crypto/bcrypt"
    "rest_api_golang/internal/models"
    "rest_api_golang/internal/repositories"
    "rest_api_golang/pkg"
)

type AuthService struct {
    users  *repositories.UserRepo
    secret string
}

func NewAuthService(users *repositories.UserRepo, secret string) *AuthService {
    return &AuthService{users: users, secret: secret}
}

func (s *AuthService) Register(email, password string) error {
    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    u := &models.User{Email: email, Password: string(hash), Role: "user"}
    return s.users.Create(u)
}

func (s *AuthService) Login(email, password string) (string, error) {
    u, err := s.users.FindByEmail(email)
    if err != nil { return "", errors.New("invalid credentials") }
    if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
        return "", errors.New("invalid credentials")
    }
    return pkg.GenerateToken(s.secret, u.ID, u.Role, 24*time.Hour)
}
