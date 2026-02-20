package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"

	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
	pkgjwt "github.com/rcamara/debt-tracker/pkg/jwt"
)

var (
	ErrEmailTaken    = errors.New("email already in use")
	ErrInvalidCreds  = errors.New("invalid email or password")
	ErrWeakPassword  = errors.New("password does not meet requirements")
	ErrInvalidEmail  = errors.New("invalid email format")
)

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type Service struct {
	users      repository.UserRepository
	jwtManager *pkgjwt.Manager
}

func NewService(users repository.UserRepository, jwtManager *pkgjwt.Manager) *Service {
	return &Service{users: users, jwtManager: jwtManager}
}

func (s *Service) Signup(ctx context.Context, input domain.CreateUserInput) (*domain.User, *TokenPair, error) {
	if !isValidEmail(input.Email) {
		return nil, nil, ErrInvalidEmail
	}
	if err := validatePassword(input.Password); err != nil {
		return nil, nil, err
	}

	existing, err := s.users.GetByEmail(ctx, strings.ToLower(input.Email))
	if err != nil {
		return nil, nil, fmt.Errorf("checking existing user: %w", err)
	}
	if existing != nil {
		return nil, nil, ErrEmailTaken
	}

	input.Email = strings.ToLower(input.Email)
	user, err := s.users.Create(ctx, input)
	if err != nil {
		return nil, nil, fmt.Errorf("creating user: %w", err)
	}

	tokens, err := s.issueTokens(user.ID)
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*domain.User, *TokenPair, error) {
	user, err := s.users.GetByEmail(ctx, strings.ToLower(email))
	if err != nil {
		return nil, nil, fmt.Errorf("fetching user: %w", err)
	}
	if user == nil {
		return nil, nil, ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCreds
	}

	tokens, err := s.issueTokens(user.ID)
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

func (s *Service) RefreshTokens(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims, err := s.jwtManager.Validate(refreshToken)
	if err != nil {
		return nil, ErrInvalidCreds
	}
	if claims.TokenType != "refresh" {
		return nil, ErrInvalidCreds
	}

	return s.issueTokens(claims.UserID)
}

func (s *Service) issueTokens(userID string) (*TokenPair, error) {
	access, err := s.jwtManager.IssueAccessToken(userID)
	if err != nil {
		return nil, fmt.Errorf("issuing access token: %w", err)
	}
	refresh, err := s.jwtManager.IssueRefreshToken(userID)
	if err != nil {
		return nil, fmt.Errorf("issuing refresh token: %w", err)
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func isValidEmail(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	return len(parts[0]) > 0 && strings.Contains(parts[1], ".")
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("%w: must be at least 8 characters", ErrWeakPassword)
	}
	var hasUpper, hasLower, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit {
		return fmt.Errorf("%w: must contain uppercase, lowercase, and digit", ErrWeakPassword)
	}
	return nil
}
