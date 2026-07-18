package services

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/yashs/kubepilotgo/internal/models"
	"github.com/yashs/kubepilotgo/internal/rbac"
	"github.com/yashs/kubepilotgo/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrUserExists   = errors.New("user already exists")
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidRole  = errors.New("invalid role")
)

type UsersService struct {
	users *repository.UserRepository
	db    *gorm.DB
}

func NewUsersService(users *repository.UserRepository, db *gorm.DB) *UsersService {
	return &UsersService{users: users, db: db}
}

func (s *UsersService) List() ([]models.User, error) {
	return s.users.List()
}

type CreateUserInput struct {
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

func (s *UsersService) Create(in CreateUserInput) (*models.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.Password == "" {
		return nil, errors.New("username and password required")
	}
	if in.Role == "" {
		in.Role = "viewer"
	}
	if in.Role != "admin" && in.Role != "operator" && in.Role != "viewer" {
		return nil, ErrInvalidRole
	}
	if _, err := s.users.FindByUsername(in.Username); err == nil {
		return nil, ErrUserExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := models.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	perms, _ := json.Marshal(normalizePermissions(in.Permissions))
	user := &models.User{
		Username:     in.Username,
		PasswordHash: hash,
		Role:         in.Role,
		Permissions:  string(perms),
	}
	if err := s.users.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

type UpdateUserInput struct {
	Role        *string  `json:"role"`
	Password    *string  `json:"password"`
	Permissions []string `json:"permissions"`
}

func (s *UsersService) Update(id uint, in UpdateUserInput) (*models.User, error) {
	user, err := s.users.FindByID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	if in.Role != nil {
		role := *in.Role
		if role != "admin" && role != "operator" && role != "viewer" {
			return nil, ErrInvalidRole
		}
		user.Role = role
	}
	if in.Password != nil && *in.Password != "" {
		hash, err := models.HashPassword(*in.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hash
	}
	if in.Permissions != nil {
		perms, _ := json.Marshal(normalizePermissions(in.Permissions))
		user.Permissions = string(perms)
	}
	if err := s.users.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UsersService) Delete(id uint) error {
	user, err := s.users.FindByID(id)
	if err != nil {
		return ErrUserNotFound
	}
	if user.Username == "admin" {
		return errors.New("cannot delete built-in admin")
	}
	return s.users.Delete(id)
}

func (s *UsersService) Permissions() []string {
	return rbac.AllPermissions
}

func (s *UsersService) Audit(actorID uint, action, resource, ip string) error {
	uid := actorID
	return s.db.Create(&models.AuditLog{
		UserID:    &uid,
		Action:    action,
		Resource:  resource,
		IPAddress: ip,
		CreatedAt: time.Now(),
	}).Error
}

func normalizePermissions(perms []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(perms))
	allowed := map[string]bool{}
	for _, p := range rbac.AllPermissions {
		allowed[p] = true
	}
	allowed["*"] = true
	for _, p := range perms {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] || !allowed[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}
