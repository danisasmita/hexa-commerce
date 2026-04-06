package database

import (
	"backend/internal/core/domain"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
)

func NewPostgresDB(host, user, password, dbname, port string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// ══════════════════════════════════════════
	// STEP: Aktifkan Tracing Database (OTel)
	// ══════════════════════════════════════════
	if err := db.Use(otelgorm.NewPlugin()); err != nil {
		return nil, fmt.Errorf("failed to initialize otelgorm: %w", err)
	}
	log.Println("✅ OpenTelemetry Tracing enabled for database")

	// AutoMigrate: GORM otomatis membuat/update tabel berdasarkan struct domain
	// Tambahkan domain baru di sini saat project berkembang
	err = db.AutoMigrate(
		&domain.User{},
		// &domain.Product{}, // ← tambah nanti
	)
	if err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database migration completed")

	return db, nil
}
