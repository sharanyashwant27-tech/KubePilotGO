package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/yashs/kubepilotgo/internal/alerts"
	"github.com/yashs/kubepilotgo/internal/models"
	"gorm.io/gorm"
)

type AlertsStoreService struct {
	DB *gorm.DB
	AM *alerts.Client
}

func NewAlertsStoreService(db *gorm.DB, am *alerts.Client) *AlertsStoreService {
	return &AlertsStoreService{DB: db, AM: am}
}

func (s *AlertsStoreService) SyncHistory(rawAlerts []map[string]interface{}) error {
	now := time.Now()
	for _, a := range rawAlerts {
		labels := stringMap(a["labels"])
		annotations := stringMap(a["annotations"])
		fingerprint, _ := a["fingerprint"].(string)
		if fingerprint == "" {
			fingerprint = labels["alertname"] + "|" + labels["severity"]
		}
		labelsJSON, _ := json.Marshal(labels)
		summary := annotations["summary"]
		if summary == "" {
			summary = annotations["description"]
		}
		state := ""
		if status, ok := a["status"].(map[string]interface{}); ok {
			state, _ = status["state"].(string)
		} else if s, ok := a["status"].(string); ok {
			state = s
		}
		rec := models.AlertHistory{
			Fingerprint: fingerprint,
			AlertName:   labels["alertname"],
			Severity:    labels["severity"],
			State:       state,
			Summary:     summary,
			LabelsJSON:  string(labelsJSON),
			SeenAt:      now,
		}
		var existing models.AlertHistory
		err := s.DB.Where("fingerprint = ? AND seen_at > ?", fingerprint, now.Add(-10*time.Minute)).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			_ = s.DB.Create(&rec).Error
		}
	}
	return nil
}

func stringMap(v interface{}) map[string]string {
	out := map[string]string{}
	m, ok := v.(map[string]interface{})
	if !ok {
		return out
	}
	for k, val := range m {
		out[k] = fmt.Sprint(val)
	}
	return out
}

func (s *AlertsStoreService) ListHistory(limit int) ([]models.AlertHistory, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var items []models.AlertHistory
	err := s.DB.Order("seen_at desc").Limit(limit).Find(&items).Error
	return items, err
}

func (s *AlertsStoreService) Acknowledge(userID uint, fingerprint, alertName, severity, note string, hours int) (*models.AlertAcknowledgement, error) {
	if hours <= 0 {
		hours = 24
	}
	exp := time.Now().Add(time.Duration(hours) * time.Hour)
	ack := models.AlertAcknowledgement{
		UserID:      userID,
		Fingerprint: fingerprint,
		AlertName:   alertName,
		Severity:    severity,
		Note:        note,
		AckedAt:     time.Now(),
		ExpiresAt:   &exp,
	}
	if err := s.DB.Create(&ack).Error; err != nil {
		return nil, err
	}
	return &ack, nil
}

func (s *AlertsStoreService) ListAcks() ([]models.AlertAcknowledgement, error) {
	var items []models.AlertAcknowledgement
	err := s.DB.Where("expires_at IS NULL OR expires_at > ?", time.Now()).Order("acked_at desc").Find(&items).Error
	return items, err
}

func (s *AlertsStoreService) ListChannels() ([]models.NotificationChannel, error) {
	var items []models.NotificationChannel
	err := s.DB.Order("name asc").Find(&items).Error
	return items, err
}

func (s *AlertsStoreService) UpsertChannel(ch *models.NotificationChannel) error {
	var existing models.NotificationChannel
	err := s.DB.Where("name = ?", ch.Name).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return s.DB.Create(ch).Error
	}
	if err != nil {
		return err
	}
	existing.Type = ch.Type
	existing.Config = ch.Config
	existing.Enabled = ch.Enabled
	return s.DB.Save(&existing).Error
}

func (s *AlertsStoreService) DeleteChannel(id uint) error {
	return s.DB.Delete(&models.NotificationChannel{}, id).Error
}
