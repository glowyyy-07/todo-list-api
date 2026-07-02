package service

import (
	"errors"
	"os"
	"time"
	"todo-list-api/dto"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *authService) Register(req dto.RegisterRequest) (dto.RegisterResponse, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.RegisterResponse{}, errors.New("gagal memproses password")
	}

	err = s.authRepo.Register(req.Username, string(hashedBytes))
	if err != nil {
		return dto.RegisterResponse{}, errors.New("username sudah digunakan")
	}

	return dto.RegisterResponse{
		Message: "Registrasi berhasil",
	}, nil
}

func (s *authService) Login(req dto.LoginRequest) (dto.LoginResponse, error) {
	hashedPassword, err := s.authRepo.FindUserByUsername(req.Username)
	if err != nil {
		return dto.LoginResponse{}, errors.New("username atau password salah")
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password))
	if err != nil {
		return dto.LoginResponse{}, errors.New("username atau password salah")
	}

	claims := jwt.MapClaims{
		"username": req.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return dto.LoginResponse{}, errors.New("gagal membuat token")
	}

	return dto.LoginResponse{
		Message: "Login berhasil",
		Token:   tokenString,
	}, nil
}