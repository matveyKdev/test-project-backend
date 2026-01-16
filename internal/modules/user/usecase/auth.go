package usecase

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	sharedmiddleware "test-project/internal/shared/middleware"
	userdomain "test-project/internal/modules/user/domain"
)

var (
	ErrInvalidInitData = errors.New("invalid init data")
	ErrInitDataExpired = errors.New("init data expired")
)

type AuthService struct {
	users       userdomain.UserRepository
	botToken    string
	jwtSecret   []byte
	tokenTTL    time.Duration
	initDataTTL time.Duration
	devMode     bool
	now         func() time.Time
}

type AuthResult struct {
	User  userdomain.User
	Token string
}

func NewAuthService(users userdomain.UserRepository, botToken, jwtSecret string, tokenTTL, initDataTTL time.Duration, devMode bool) *AuthService {
	return &AuthService{
		users:       users,
		botToken:    botToken,
		jwtSecret:   []byte(jwtSecret),
		tokenTTL:    tokenTTL,
		initDataTTL: initDataTTL,
		devMode:     devMode,
		now:         time.Now,
	}
}

func (s *AuthService) Authenticate(ctx context.Context, initData string) (AuthResult, error) {
	if s.devMode {
		if userID, ok := parseDevUserID(initData); ok {
			return s.authorizeUser(ctx, userID)
		}
	}

	parsed, err := sharedmiddleware.ValidateInitData(initData, s.botToken)
	if err != nil {
		return AuthResult{}, ErrInvalidInitData
	}

	if s.initDataTTL > 0 {
		authTime := time.Unix(parsed.AuthDate, 0)
		if s.now().After(authTime.Add(s.initDataTTL)) {
			return AuthResult{}, ErrInitDataExpired
		}
	}

	return s.authorizeUser(ctx, parsed.UserID)
}

func (s *AuthService) signToken(userID int64) (string, error) {
	now := s.now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
		IssuedAt:  jwt.NewNumericDate(now),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *AuthService) authorizeUser(ctx context.Context, userID int64) (AuthResult, error) {
	if userID <= 0 {
		return AuthResult{}, ErrInvalidInitData
	}

	user, err := s.users.Upsert(ctx, userdomain.User{ID: userID, Balance: 0})
	if err != nil {
		return AuthResult{}, err
	}

	token, err := s.signToken(user.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{User: user, Token: token}, nil
}

func parseDevUserID(initData string) (int64, bool) {
	if !strings.HasPrefix(initData, "dev:") {
		return 0, false
	}

	raw := strings.TrimSpace(strings.TrimPrefix(initData, "dev:"))
	if raw == "" {
		return 0, false
	}

	userID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || userID <= 0 {
		return 0, false
	}

	return userID, true
}
