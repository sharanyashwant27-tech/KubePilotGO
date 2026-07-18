package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"

	"github.com/yashs/kubepilotgo/internal/models"
	"gorm.io/gorm"
)

type GroupsService struct {
	DB *gorm.DB
}

func NewGroupsService(db *gorm.DB) *GroupsService {
	return &GroupsService{DB: db}
}

func (s *GroupsService) List() ([]models.Group, error) {
	var items []models.Group
	err := s.DB.Order("name asc").Find(&items).Error
	return items, err
}

func (s *GroupsService) Create(name, description string, permissions []string) (*models.Group, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name required")
	}
	perms, _ := json.Marshal(normalizePermissions(permissions))
	g := &models.Group{Name: name, Description: description, Permissions: string(perms)}
	if err := s.DB.Create(g).Error; err != nil {
		return nil, err
	}
	return g, nil
}

func (s *GroupsService) Update(id uint, description *string, permissions []string) (*models.Group, error) {
	var g models.Group
	if err := s.DB.First(&g, id).Error; err != nil {
		return nil, err
	}
	if description != nil {
		g.Description = *description
	}
	if permissions != nil {
		perms, _ := json.Marshal(normalizePermissions(permissions))
		g.Permissions = string(perms)
	}
	if err := s.DB.Save(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (s *GroupsService) Delete(id uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", id).Delete(&models.GroupMember{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Group{}, id).Error
	})
}

func (s *GroupsService) Members(groupID uint) ([]models.GroupMember, error) {
	var items []models.GroupMember
	err := s.DB.Where("group_id = ?", groupID).Find(&items).Error
	return items, err
}

func (s *GroupsService) AddMember(groupID, userID uint) error {
	m := models.GroupMember{GroupID: groupID, UserID: userID}
	return s.DB.Where(models.GroupMember{GroupID: groupID, UserID: userID}).FirstOrCreate(&m).Error
}

func (s *GroupsService) RemoveMember(groupID, userID uint) error {
	return s.DB.Where("group_id = ? AND user_id = ?", groupID, userID).Delete(&models.GroupMember{}).Error
}

// PermissionsForUser merges direct user permissions with group permissions.
func (s *GroupsService) PermissionsForUser(userID uint, direct string) []string {
	seen := map[string]bool{}
	out := []string{}
	var directPerms []string
	_ = json.Unmarshal([]byte(direct), &directPerms)
	for _, p := range directPerms {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	var memberships []models.GroupMember
	if err := s.DB.Where("user_id = ?", userID).Find(&memberships).Error; err != nil {
		return out
	}
	for _, m := range memberships {
		var g models.Group
		if err := s.DB.First(&g, m.GroupID).Error; err != nil {
			continue
		}
		var perms []string
		_ = json.Unmarshal([]byte(g.Permissions), &perms)
		for _, p := range perms {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

type NotificationDispatchService struct {
	DB *gorm.DB
}

func NewNotificationDispatchService(db *gorm.DB) *NotificationDispatchService {
	return &NotificationDispatchService{DB: db}
}

func (s *NotificationDispatchService) TestChannel(id uint) (map[string]interface{}, error) {
	var ch models.NotificationChannel
	if err := s.DB.First(&ch, id).Error; err != nil {
		return nil, err
	}
	if !ch.Enabled {
		return nil, errors.New("channel disabled")
	}
	var cfg map[string]interface{}
	_ = json.Unmarshal([]byte(ch.Config), &cfg)
	msg := fmt.Sprintf("KubePilotGO test notification (%s) at %s", ch.Name, time.Now().Format(time.RFC3339))
	switch strings.ToLower(ch.Type) {
	case "webhook", "slack":
		url, _ := cfg["webhookUrl"].(string)
		if url == "" {
			url, _ = cfg["url"].(string)
		}
		if url == "" {
			return nil, errors.New("webhookUrl required in channel config")
		}
		body := fmt.Sprintf(`{"text":%q}`, msg)
		resp, err := http.Post(url, "application/json", strings.NewReader(body))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("webhook status %d", resp.StatusCode)
		}
		return map[string]interface{}{"status": "sent", "type": ch.Type}, nil
	case "email":
		to, _ := cfg["to"].(string)
		from, _ := cfg["from"].(string)
		host, _ := cfg["smtpHost"].(string)
		if to == "" || from == "" || host == "" {
			return nil, errors.New("email channel requires to, from, smtpHost")
		}
		addr := host
		if !strings.Contains(host, ":") {
			addr = host + ":587"
		}
		err := smtp.SendMail(addr, nil, from, []string{to}, []byte("Subject: KubePilotGO test\r\n\r\n"+msg))
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"status": "sent", "type": "email"}, nil
	default:
		return nil, fmt.Errorf("unsupported channel type %q", ch.Type)
	}
}
