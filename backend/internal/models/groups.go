package models

import "time"

type Group struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;size:128;not null" json:"name"`
	Description string    `gorm:"size:512" json:"description"`
	Permissions string    `gorm:"type:text;not null;default:'[]'" json:"permissions"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type GroupMember struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	GroupID   uint      `gorm:"uniqueIndex:idx_group_user;not null" json:"groupId"`
	UserID    uint      `gorm:"uniqueIndex:idx_group_user;index;not null" json:"userId"`
	CreatedAt time.Time `json:"createdAt"`
}
