package models

import "time"

type Cluster struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	Name            string     `gorm:"uniqueIndex;size:128;not null" json:"name"`
	Server          string     `gorm:"size:512" json:"server"`
	Context         string     `gorm:"size:128" json:"context"`
	KubeConfig      string     `gorm:"type:text;not null" json:"-"`
	Source          string     `gorm:"size:32;not null;default:manual" json:"source"` // manual | import
	LastStatus      string     `gorm:"size:32" json:"lastStatus"`
	LastCheckedAt   *time.Time `json:"lastCheckedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
