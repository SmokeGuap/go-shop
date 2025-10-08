package user

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-shop/internal/auth"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type stubRepository struct {
	createFunc     func(ctx context.Context, u *User) error
	getByIDFunc    func(ctx context.Context, id uint) (User, error)
	getByEmailFunc func(ctx context.Context, email string) (User, error)
}

func (s *stubRepository) Create(ctx context.Context, u *User) error {
	if s.createFunc != nil {
		return s.createFunc(ctx, u)
	}
	return nil
}

func (s *stubRepository) GetByID(ctx context.Context, id uint) (User, error) {
	if s.getByIDFunc != nil {
		return s.getByIDFunc(ctx, id)
	}
	return User{}, nil
}

func (s *stubRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	if s.getByEmailFunc != nil {
		return s.getByEmailFunc(ctx, email)
	}
	return User{}, nil
}

type stubTokenIssuer struct {
	generateFunc func(userID uint, role string) (string, error)
}

func (s *stubTokenIssuer) Generate(userID uint, role string) (string, error) {
	if s.generateFunc != nil {
		return s.generateFunc(userID, role)
	}
	return "test-token", nil
}

func passwordHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate password hash: %v", err)
	}
	return string(hash)
}

func requestWithClaims(method, target, body string, claims *auth.TokenClaims) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if claims != nil {
		r = r.WithContext(auth.WithClaims(r.Context(), *claims))
	}
	return r
}

func TestUserHandler_Register(t *testing.T) {
	validBody := `{"email":"Test@Test.COM","password":"password123"}`

	tests := []struct {
		name       string
		body       string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name: "successfully registers user",
			body: validBody,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, u *User) error {
					if u.Email != "test@test.com" {
						return fmt.Errorf("email was not normalized: %q", u.Email)
					}
					u.ID = 7
					return nil
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid JSON",
			body:       `{"email":`,
			stub:       &stubRepository{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			body:       `{"email":"not-an-email","password":"short"}`,
			stub:       &stubRepository{},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "email taken",
			body: validBody,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, u *User) error {
					return ErrEmailTaken
				},
			},
			wantStatus: http.StatusConflict,
		},
		{
			name: "database error",
			body: validBody,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, u *User) error {
					return errors.New("insert failed")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(NewService(tt.stub, &stubTokenIssuer{}))
			req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.Register(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus != http.StatusCreated {
				return
			}
			var body UserResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.ID != 7 || body.Email != "test@test.com" || body.Role != RoleUser || !body.IsActive {
				t.Errorf("response = %+v, unexpected user fields", body)
			}
		})
	}
}

func TestUserHandler_Login(t *testing.T) {
	const password = "password123"
	validBody := `{"email":"test@test.com","password":"password123"}`

	tests := []struct {
		name       string
		body       string
		stub       *stubRepository
		tokens     *stubTokenIssuer
		wantStatus int
	}{
		{
			name: "successfully logs in",
			body: validBody,
			stub: &stubRepository{
				getByEmailFunc: func(ctx context.Context, email string) (User, error) {
					return User{
						Model:        gorm.Model{ID: 7},
						Email:        email,
						PasswordHash: passwordHash(t, password),
						Role:         RoleUser,
						IsActive:     true,
					}, nil
				},
			},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid JSON",
			body:       `{"email":`,
			stub:       &stubRepository{},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			body:       `{"email":"bad","password":"short"}`,
			stub:       &stubRepository{},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "wrong password",
			body: validBody,
			stub: &stubRepository{
				getByEmailFunc: func(ctx context.Context, email string) (User, error) {
					return User{
						Model:        gorm.Model{ID: 7},
						Email:        email,
						PasswordHash: passwordHash(t, "different-password"),
						Role:         RoleUser,
						IsActive:     true,
					}, nil
				},
			},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "inactive user",
			body: validBody,
			stub: &stubRepository{
				getByEmailFunc: func(ctx context.Context, email string) (User, error) {
					return User{
						Model:        gorm.Model{ID: 7},
						Email:        email,
						PasswordHash: passwordHash(t, password),
						Role:         RoleUser,
						IsActive:     false,
					}, nil
				},
			},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "user not found",
			body: validBody,
			stub: &stubRepository{
				getByEmailFunc: func(ctx context.Context, email string) (User, error) {
					return User{}, ErrNotFound
				},
			},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "database error",
			body: validBody,
			stub: &stubRepository{
				getByEmailFunc: func(ctx context.Context, email string) (User, error) {
					return User{}, errors.New("db error")
				},
			},
			tokens:     &stubTokenIssuer{},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name: "token generation error",
			body: validBody,
			stub: &stubRepository{
				getByEmailFunc: func(ctx context.Context, email string) (User, error) {
					return User{
						Model:        gorm.Model{ID: 7},
						Email:        email,
						PasswordHash: passwordHash(t, password),
						Role:         RoleUser,
						IsActive:     true,
					}, nil
				},
			},
			tokens: &stubTokenIssuer{
				generateFunc: func(userID uint, role string) (string, error) {
					return "", errors.New("sign failed")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(NewService(tt.stub, tt.tokens))
			req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var body LoginResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.Token != "test-token" || body.User.ID != 7 || body.User.Email != "test@test.com" {
					t.Errorf("response = %+v, unexpected login fields", body)
				}
			}
		})
	}
}

func TestUserHandler_Me(t *testing.T) {
	claims := &auth.TokenClaims{UserID: 7, Role: RoleUser}

	tests := []struct {
		name       string
		claims     *auth.TokenClaims
		stub       *stubRepository
		wantStatus int
	}{
		{
			name:   "successfully returns current user",
			claims: claims,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id uint) (User, error) {
					return User{
						Model:    gorm.Model{ID: id},
						Email:    "test@test.com",
						Role:     RoleUser,
						IsActive: true,
					}, nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing claims",
			claims:     nil,
			stub:       &stubRepository{},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "user not found",
			claims: claims,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id uint) (User, error) {
					return User{}, ErrNotFound
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "database error",
			claims: claims,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id uint) (User, error) {
					return User{}, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(NewService(tt.stub, &stubTokenIssuer{}))
			req := requestWithClaims(http.MethodGet, "/auth/me", "", tt.claims)
			rec := httptest.NewRecorder()

			h.Me(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var body UserResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.ID != 7 || body.Email != "test@test.com" {
					t.Errorf("response = %+v, want current user", body)
				}
			}
		})
	}
}
