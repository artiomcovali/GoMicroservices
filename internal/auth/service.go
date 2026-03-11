package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/artiomcovali/rideshare/internal/cache"
	"github.com/artiomcovali/rideshare/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo  *Repository
	cache *cache.RedisCache
}

func NewService(repo *Repository, cache *cache.RedisCache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
	if req.Role != "rider" && req.Role != "driver" {
		return nil, errors.New("role must be 'rider' or 'driver'")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		Name:         req.Name,
		Role:         req.Role,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	// Cache user data
	cacheKey := fmt.Sprintf("user:%d", user.ID)
	_ = s.cache.Set(ctx, cacheKey, user, 15*time.Minute)

	return &models.AuthResponse{Token: token, User: *user}, nil
}

func (s *Service) Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, err
	}

	// Cache user data
	cacheKey := fmt.Sprintf("user:%d", user.ID)
	_ = s.cache.Set(ctx, cacheKey, user, 15*time.Minute)

	return &models.AuthResponse{Token: token, User: *user}, nil
}

func (s *Service) GetUser(ctx context.Context, userID int) (*models.User, error) {
	// Try cache first
	cacheKey := fmt.Sprintf("user:%d", userID)
	var user models.User
	if err := s.cache.Get(ctx, cacheKey, &user); err == nil {
		return &user, nil
	}

	// Fallback to database
	dbUser, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	_ = s.cache.Set(ctx, cacheKey, dbUser, 15*time.Minute)
	return dbUser, nil
}

func (s *Service) generateToken(user *models.User) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
