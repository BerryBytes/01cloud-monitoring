package repository

import (
	"bytes"
	"net/http"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

type Activity struct{}

func NewRepo(db *gorm.DB) models.EnvironmentInterface {
	return &Repository{DB: db}
}

func NewActivity() models.ActivityInterface {
	return &Activity{}
}

func (r *Repository) GetByID(eid uint64) (*models.Environment, error) {
	var err error
	data := models.Environment{}
	err = r.DB.Model(&models.Environment{}).Preload("Application").Preload("Application.Cluster").Preload("Application.Plugin").Preload("Application.Project").Preload("Application.Project.Organization").Preload("Resource").Preload("Parent").Where("id=?", eid).Take(&data).Error
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (r *Activity) SaveActivity(apiServerUrl string, data []byte) error {
	_, err := http.Post(apiServerUrl, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) GetByHelmID(pid uint64) (*models.Environment, error) {
	var err error
	data := models.HelmEnvironment{}
	envData := models.Environment{}
	err = r.DB.Model(&models.HelmEnvironment{}).
		Preload("Application").
		Preload("Application.Cluster").
		Where("ID = ?", pid).Take(&data).Error

	if err != nil {
		return nil, err
	}
	envData.ID = data.ID
	envData.Application = data.Application

	return &envData, nil
}

func (r *Repository) GetClusterByID(pid uint64) (*models.Cluster, error) {
	cluster := models.Cluster{}
	err := r.DB.Model(&models.Cluster{}).Where("id = ?", pid).Take(&cluster).Error
	if err != nil {
		return &models.Cluster{}, err
	}
	return &cluster, nil
}

func (r *Repository) GetByNameAndClusterID(cid uint64, packageName string) (*models.OperatorRequest, error) {
	data := models.OperatorRequest{}
	err := r.DB.Model(&models.OperatorRequest{}).
		Where("cluster_request_id = ?", cid).
		Where("package_name = ?", packageName).
		Take(&data).Error
	if err != nil {
		return nil, err
	}
	return &data, nil
}
