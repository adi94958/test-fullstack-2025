package service

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"

	"soal2/domain"
)

type AuthService struct {
	repo domain.UserRepository
}

func NewAuthService(repo domain.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Login(username, password string) (*domain.User, error) {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Password != hashSHA1(password) {
		return nil, errors.New("wrong username or password")
	}
	return user, nil
}

func hashSHA1(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}
