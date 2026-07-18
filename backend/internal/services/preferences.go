package services

import (
	"errors"
	"time"

	"github.com/yashs/kubepilotgo/internal/models"
	"gorm.io/gorm"
)

type PreferencesService struct {
	DB *gorm.DB
}

func NewPreferencesService(db *gorm.DB) *PreferencesService {
	return &PreferencesService{DB: db}
}

func (s *PreferencesService) ListFavorites(userID uint) ([]models.Favorite, error) {
	var items []models.Favorite
	err := s.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&items).Error
	return items, err
}

func (s *PreferencesService) AddFavorite(userID uint, resource string) (*models.Favorite, error) {
	item := models.Favorite{UserID: userID, Resource: resource}
	if err := s.DB.Where(models.Favorite{UserID: userID, Resource: resource}).FirstOrCreate(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *PreferencesService) RemoveFavorite(userID uint, id uint) error {
	return s.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Favorite{}).Error
}

func (s *PreferencesService) ListFilters(userID uint) ([]models.SavedFilter, error) {
	var items []models.SavedFilter
	err := s.DB.Where("user_id = ?", userID).Order("updated_at desc").Find(&items).Error
	return items, err
}

func (s *PreferencesService) SaveFilter(userID uint, name, filter string) (*models.SavedFilter, error) {
	item := models.SavedFilter{UserID: userID, Name: name, Filter: filter}
	if err := s.DB.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *PreferencesService) DeleteFilter(userID, id uint) error {
	return s.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.SavedFilter{}).Error
}

func (s *PreferencesService) GetNotificationSettings(userID uint) (*models.NotificationSetting, error) {
	var item models.NotificationSetting
	err := s.DB.Where("user_id = ?", userID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		item = models.NotificationSetting{UserID: userID, Settings: "{}"}
		if createErr := s.DB.Create(&item).Error; createErr != nil {
			return nil, createErr
		}
		return &item, nil
	}
	return &item, err
}

func (s *PreferencesService) UpdateNotificationSettings(userID uint, settings string) (*models.NotificationSetting, error) {
	item, err := s.GetNotificationSettings(userID)
	if err != nil {
		return nil, err
	}
	item.Settings = settings
	if err := s.DB.Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *PreferencesService) ListAudit(limit int) ([]models.AuditLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var items []models.AuditLog
	err := s.DB.Order("created_at desc").Limit(limit).Find(&items).Error
	return items, err
}

func (s *PreferencesService) WriteAudit(userID *uint, action, resource, details, ip string) error {
	return s.DB.Create(&models.AuditLog{
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		Details:   details,
		IPAddress: ip,
		CreatedAt: time.Now(),
	}).Error
}
