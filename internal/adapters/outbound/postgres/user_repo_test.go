package postgres

import (
	"backend/internal/core/domain"
	"context"
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gorm_postgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(ctx context.Context) (*gorm.DB, func(), error) {
	dbName := "testdb"
	dbUser := "postgres"
	dbPassword := "password"

	postgresContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		if err := postgresContainer.Terminate(ctx); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
	}

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		cleanup()
		return nil, nil, err
	}

	var db *gorm.DB
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(gorm_postgres.Open(connStr), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Attempt %d: database not ready, retrying in 2 seconds...", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		cleanup()
		return nil, nil, err
	}

	// AutoMigrate the domain entity
	db.AutoMigrate(&domain.User{})

	return db, cleanup, nil
}

func TestUserRepository_Create(t *testing.T) {
	ctx := context.Background()
	db, cleanup, err := setupTestDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	repo := NewUserRepository(db) // We'll implement this in Step 6

	user := &domain.User{
		Email: "test-repo@example.com",
		Name:  "Test User",
	}

	t.Run("success", func(t *testing.T) {
		err := repo.Create(ctx, user)
		assert.NoError(t, err)

		var savedUser domain.User
		db.First(&savedUser, "email = ?", user.Email)
		assert.Equal(t, user.Email, savedUser.Email)
		assert.NotZero(t, savedUser.ID)
	})
}

func TestUserRepository_GetByID(t *testing.T) {
	ctx := context.Background()
	db, cleanup, err := setupTestDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	repo := NewUserRepository(db)
	user := &domain.User{
		Email: "test-id@example.com",
		Name:  "Test ID",
	}
	repo.Create(ctx, user)

	t.Run("success", func(t *testing.T) {
		found, err := repo.GetByID(ctx, "1")
		assert.NoError(t, err)
		assert.NotNil(t, found)
		assert.Equal(t, user.Email, found.Email)
	})

	t.Run("not found", func(t *testing.T) {
		found, err := repo.GetByID(ctx, "999")
		assert.NoError(t, err)
		assert.Nil(t, found)
	})

	t.Run("system error", func(t *testing.T) {
		// Trik: Tutup koneksi database secara paksa untuk memicu error sistem
		sqlDB, _ := db.DB()
		sqlDB.Close()

		found, err := repo.GetByID(ctx, "1")
		assert.Error(t, err)
		assert.Nil(t, found)
	})
}

func TestUserRepository_GetByEmail(t *testing.T) {
	ctx := context.Background()
	db, cleanup, err := setupTestDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	repo := NewUserRepository(db)
	email := "test-email@example.com"
	user := &domain.User{
		Email: email,
		Name:  "Test Email",
	}
	repo.Create(ctx, user)

	t.Run("success", func(t *testing.T) {
		found, err := repo.GetByEmail(ctx, email)
		assert.NoError(t, err)
		assert.NotNil(t, found)
		assert.Equal(t, email, found.Email)
	})

	t.Run("not found", func(t *testing.T) {
		found, err := repo.GetByEmail(ctx, "wrong@example.com")
		assert.NoError(t, err)
		assert.Nil(t, found)
	})

	t.Run("system error", func(t *testing.T) {
		// Trik: Tutup koneksi database secara paksa
		sqlDB, _ := db.DB()
		sqlDB.Close()

		found, err := repo.GetByEmail(ctx, email)
		assert.Error(t, err)
		assert.Nil(t, found)
	})
}
