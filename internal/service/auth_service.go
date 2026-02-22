package service

import (
	"context"
	"errors"
	"time"

	"github.com/djordjenikolic960/taskforge/internal/repo"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserRepo interface {
	Create(ctx context.Context, id, email, passwordHash string) error
	FindByEmail(ctx context.Context, email string) (id string, passwordHash string, err error)
	GetByID(ctx context.Context, id string) (string, time.Time, error)
}

type AuthService struct {
	users     UserRepo
	jwtSecret []byte
}

func NewAuthService(users UserRepo, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: []byte(jwtSecret)}
}

func (s *AuthService) Signup(ctx context.Context, email, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	err = s.users.Create(ctx, uuid.NewString(), email, string(hash))
	if err != nil {
		// Map DB "duplicate email" into a clean domain/service error.
		if repo.IsUniqueViolation(err) {
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	id, hash, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		// For login, don't leak whether email exists. Treat as invalid credentials.
		return "", ErrInvalidCredentials
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}

	claims := jwt.MapClaims{
		"sub": id,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}
	return signed, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID string) (string, time.Time, error) {
	email, createdAt, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", time.Time{}, ErrNotFound
		}
		// some other DB error
		return "", time.Time{}, err
	}
	return email, createdAt, nil
}
