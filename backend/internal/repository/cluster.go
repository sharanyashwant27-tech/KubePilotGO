package repository

import (
	"github.com/yashs/kubepilotgo/internal/models"
	"gorm.io/gorm"
)

type ClusterRepository struct {
	db *gorm.DB
}

func NewClusterRepository(db *gorm.DB) *ClusterRepository {
	return &ClusterRepository{db: db}
}

func (r *ClusterRepository) List() ([]models.Cluster, error) {
	var items []models.Cluster
	err := r.db.Order("name asc").Find(&items).Error
	return items, err
}

func (r *ClusterRepository) Get(id uint) (*models.Cluster, error) {
	var cluster models.Cluster
	if err := r.db.First(&cluster, id).Error; err != nil {
		return nil, err
	}
	return &cluster, nil
}

func (r *ClusterRepository) FindByName(name string) (*models.Cluster, error) {
	var cluster models.Cluster
	if err := r.db.Where("name = ?", name).First(&cluster).Error; err != nil {
		return nil, err
	}
	return &cluster, nil
}

func (r *ClusterRepository) Create(cluster *models.Cluster) error {
	return r.db.Create(cluster).Error
}

func (r *ClusterRepository) Update(cluster *models.Cluster) error {
	return r.db.Save(cluster).Error
}

func (r *ClusterRepository) Delete(id uint) error {
	return r.db.Delete(&models.Cluster{}, id).Error
}
