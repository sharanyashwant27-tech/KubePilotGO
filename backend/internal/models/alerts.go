package models

import "time"

type AlertAcknowledgement struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index;not null" json:"userId"`
	Fingerprint string   `gorm:"index;size:128;not null" json:"fingerprint"`
	AlertName string     `gorm:"size:256" json:"alertName"`
	Severity  string     `gorm:"size:64" json:"severity"`
	Note      string     `gorm:"type:text" json:"note"`
	AckedAt   time.Time  `gorm:"index;not null" json:"ackedAt"`
	ExpiresAt *time.Time `gorm:"index" json:"expiresAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

type AlertHistory struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Fingerprint string    `gorm:"index;size:128;not null" json:"fingerprint"`
	AlertName   string    `gorm:"size:256;index" json:"alertName"`
	Severity    string    `gorm:"size:64;index" json:"severity"`
	State       string    `gorm:"size:64" json:"state"`
	Summary     string    `gorm:"type:text" json:"summary"`
	LabelsJSON  string    `gorm:"type:text" json:"labelsJson"`
	SeenAt      time.Time `gorm:"index;not null" json:"seenAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

type NotificationChannel struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"uniqueIndex;size:128;not null" json:"name"`
	Type      string    `gorm:"size:32;not null" json:"type"` // slack, email, webhook
	Config    string    `gorm:"type:text;not null" json:"config"`
	Enabled   bool      `gorm:"not null;default:true" json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
