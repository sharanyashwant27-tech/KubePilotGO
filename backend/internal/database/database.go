package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/glebarez/sqlite"
	"github.com/yashs/kubepilotgo/internal/models"
	"github.com/yashs/kubepilotgo/internal/repository"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func Connect(databaseURL string, log *zap.Logger) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch {
	case strings.HasPrefix(databaseURL, "postgres://"), strings.HasPrefix(databaseURL, "postgresql://"):
		dialector = postgres.Open(databaseURL)
	case strings.HasPrefix(databaseURL, "sqlite://"):
		path := strings.TrimPrefix(databaseURL, "sqlite://")
		if err := createParent(path); err != nil {
			return nil, err
		}
		dialector = sqlite.Open(path)
	default:
		if err := createParent(databaseURL); err != nil {
			return nil, err
		}
		dialector = sqlite.Open(databaseURL)
	}

	db, err := gorm.Open(dialector, &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Warn)})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(
		&models.User{}, &models.Cluster{}, &models.RefreshToken{}, &models.APIKey{},
		&models.AuditLog{}, &models.Favorite{}, &models.SavedFilter{}, &models.NotificationSetting{},
		&models.AlertAcknowledgement{}, &models.AlertHistory{}, &models.NotificationChannel{},
		&models.Group{}, &models.GroupMember{},
	); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	log.Info("database connected")
	return db, nil
}

func createParent(path string) error {
	parent := filepath.Dir(path)
	if parent == "." {
		return nil
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create sqlite dir: %w", err)
	}
	return nil
}

func SeedAdmin(db *gorm.DB, username, password string, log *zap.Logger) error {
	users := repository.NewUserRepository(db)
	if _, err := users.FindByUsername(username); err == nil {
		return nil
	} else if err != gorm.ErrRecordNotFound {
		return err
	}
	hash, err := models.HashPassword(password)
	if err != nil {
		return err
	}
	if err := users.Create(&models.User{Username: username, PasswordHash: hash, Role: "admin"}); err != nil {
		return err
	}
	log.Info("seeded admin user", zap.String("username", username))
	return nil
}
