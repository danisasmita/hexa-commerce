package services

import (
	"backend/internal/core/domain"
	"backend/internal/core/ports/outbound"
	"context"
	"errors"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

var tracer = otel.Tracer("user-service")

type userService struct {
	userRepo outbound.UserRepository
	hasher   outbound.PasswordHasher
	token    outbound.TokenManager
}

func NewUserService(
	userRepo outbound.UserRepository,
	hasher outbound.PasswordHasher,
	token outbound.TokenManager,
) *userService {
	return &userService{
		userRepo: userRepo,
		hasher:   hasher,
		token:    token,
	}
}

// Register mendaftarkan pengguna baru dengan password yang ter-hash.
func (s *userService) Register(ctx context.Context, user *domain.User) error {
	ctx, span := tracer.Start(ctx, "userService.Register")
	defer span.End()

	span.SetAttributes(attribute.String("user.email", user.Email))
	span.AddEvent("Cek apakah email sudah ada di database")

	// 1. Cek duplikasi email
	existingUser, err := s.userRepo.GetByEmail(ctx, user.Email)
	if err != nil {
		span.SetStatus(codes.Error, "database query failed")
		span.RecordError(err)
		return err
	}
	if existingUser != nil {
		span.SetStatus(codes.Error, "user registration rejected: user already exists")
		return errors.New("user already exists")
	}

	// 🔒 2. Hash Password (Security Standard)
	span.AddEvent("Hashing password")
	hashedPassword, err := s.hasher.HashPassword(user.Password)
	if err != nil {
		span.SetStatus(codes.Error, "password hashing failed")
		span.RecordError(err)
		return err
	}
	user.Password = hashedPassword

	// 3. Simpan user ke repository
	span.AddEvent("Menyimpan user dengan password ter-hash")
	err = s.userRepo.Create(ctx, user)
	if err != nil {
		span.SetStatus(codes.Error, "failed to create user")
		span.RecordError(err)
		return err
	}

	span.SetStatus(codes.Ok, "user successfully registered")
	return nil
}

// Login memvalidasi kredensial dan mengembalikan JWT Token.
func (s *userService) Login(ctx context.Context, email, password string) (string, error) {
	ctx, span := tracer.Start(ctx, "userService.Login")
	defer span.End()

	span.SetAttributes(attribute.String("user.email", email))
	span.AddEvent("Mencari user berdasarkan email")

	// 1. Cari user di DB
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		span.SetStatus(codes.Error, "database lookup failed")
		span.RecordError(err)
		return "", err
	}
	if user == nil {
		span.SetStatus(codes.Error, "login failed: user not found")
		return "", errors.New("invalid email or password")
	}

	// 🔒 2. Verifikasi Password Hash
	span.AddEvent("Memverifikasi password hash")
	if !s.hasher.CheckPasswordHash(password, user.Password) {
		span.SetStatus(codes.Error, "login failed: password mismatch")
		return "", errors.New("invalid email or password")
	}

	// 🔑 3. Generate JWT Token
	span.AddEvent("Generate JWT Token")
	token, err := s.token.GenerateToken(user.ID)
	if err != nil {
		span.SetStatus(codes.Error, "token generation failed")
		span.RecordError(err)
		return "", err
	}

	span.SetStatus(codes.Ok, "login successful")
	return token, nil
}

func (s *userService) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}
