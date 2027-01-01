package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type AuthService struct {
	users *postgres.UserRepo
	cfg   *config.Config
}

func NewAuthService(users *postgres.UserRepo, cfg *config.Config) *AuthService {
	return &AuthService{users: users, cfg: cfg}
}

type RegisterInput struct {
	Email, Password, FullName, OrgName string
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*domain.User, *domain.Organization, error) {
	if in.Email == "" || len(in.Password) < 8 || in.OrgName == "" {
		return nil, nil, errors.New("invalid input")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}
	org := &domain.Organization{ID: uuid.New(), Name: in.OrgName, Slug: uuid.NewString()[:8]}
	user := &domain.User{
		ID: uuid.New(), OrganizationID: org.ID, Email: in.Email,
		PasswordHash: string(hash), FullName: in.FullName, Role: domain.RoleOwner,
	}
	if err := s.users.CreateWithOrg(ctx, org, user); err != nil {
		return nil, nil, err
	}
	return user, org, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	claims := middleware.Claims{
		UserID: user.ID, OrgID: user.OrganizationID, Role: string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.Auth.JWTTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(s.cfg.Auth.JWTSecret))
}