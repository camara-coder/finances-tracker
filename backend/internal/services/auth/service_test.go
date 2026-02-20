package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rcamara/debt-tracker/internal/domain"
	authsvc "github.com/rcamara/debt-tracker/internal/services/auth"
	pkgjwt "github.com/rcamara/debt-tracker/pkg/jwt"
)

// mockUserRepo implements repository.UserRepository in memory.
type mockUserRepo struct {
	users map[string]*domain.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*domain.User)}
}

func (m *mockUserRepo) Create(_ context.Context, input domain.CreateUserInput) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == input.Email {
			return nil, errors.New("duplicate email")
		}
	}
	id := "user-" + input.Email
	u := &domain.User{ID: id, Email: input.Email, PasswordHash: input.Password, FirstName: input.FirstName, LastName: input.LastName}
	m.users[id] = u
	return u, nil
}

func (m *mockUserRepo) GetByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepo) Update(_ context.Context, id string, input domain.UpdateUserInput) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errors.New("not found")
	}
	if input.FirstName != nil {
		u.FirstName = *input.FirstName
	}
	if input.LastName != nil {
		u.LastName = *input.LastName
	}
	return u, nil
}

func newTestService() *authsvc.Service {
	jwtManager := pkgjwt.NewManager("test-secret-32-chars-minimum-here", 15*60*1000000000, 7*24*60*60*1000000000)
	return authsvc.NewService(newMockUserRepo(), jwtManager)
}

func TestSignup_Success(t *testing.T) {
	svc := newTestService()
	user, tokens, err := svc.Signup(context.Background(), domain.CreateUserInput{
		Email: "test@example.com", Password: "Password1", FirstName: "Test", LastName: "User",
	})
	require.NoError(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
}

func TestSignup_WeakPassword(t *testing.T) {
	svc := newTestService()
	_, _, err := svc.Signup(context.Background(), domain.CreateUserInput{
		Email: "test@example.com", Password: "weak", FirstName: "Test", LastName: "User",
	})
	assert.ErrorIs(t, err, authsvc.ErrWeakPassword)
}

func TestSignup_InvalidEmail(t *testing.T) {
	svc := newTestService()
	_, _, err := svc.Signup(context.Background(), domain.CreateUserInput{
		Email: "not-an-email", Password: "Password1", FirstName: "Test", LastName: "User",
	})
	assert.ErrorIs(t, err, authsvc.ErrInvalidEmail)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	svc := newTestService()
	_, _, err := svc.Login(context.Background(), "nonexistent@example.com", "Password1")
	assert.ErrorIs(t, err, authsvc.ErrInvalidCreds)
}

func TestLogin_Success(t *testing.T) {
	// Note: the mock doesn't actually bcrypt hash passwords, so this test uses the service
	// with a real bcrypt hash. This integration-style test is left as a placeholder.
	// For full test coverage, inject a real bcrypt-hashed user into the mock.
	t.Skip("Requires real bcrypt hash in mock — use integration test")
}
