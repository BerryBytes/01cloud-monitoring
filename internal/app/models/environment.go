package models

import (
	"time"

	"gorm.io/gorm"
)

type Environment struct {
	gorm.Model
	Name          string       `gorm:"size:255;not null;" json:"name"`
	Resource      *Resource    `gorm:"foreignkey:ResourceID" json:"resource"`
	ResourceID    uint64       `gorm:"not null;" json:"resource_id"`
	ApplicationID uint64       `gorm:"default:0" json:"application_id"`
	Application   *Application `gorm:"foreignkey:ApplicationID" json:"application" `
	Parent        *Environment `gorm:"foreignkey:ParentID" json:"parent" `
	ParentID      uint64       `gorm:"default:0" json:"parent_id"`
	ServiceType   int          `gorm:"default:0;" json:"service_type"` // template/git/image
}

type Application struct {
	gorm.Model
	Name                string  `gorm:"size:255;not null;" json:"name"`
	ProjectID           uint64  `gorm:"default:0" json:"project_id,omitempty"`
	Project             Project `gorm:"size:255;not null;" json:"project"`
	Cluster             Cluster `gorm:"size:255;not null;" json:"cluster"`
	ClusterID           uint64  `gorm:"default:0" json:"cluster_id,omitempty"`
	Plugin              Plugin  `gorm:"size:255;not null;" json:"plugin"`
	PluginID            uint64  `gorm:"default:0" json:"plugin_id,omitempty"`
	OperatorPackageName string  `gorm:"size:255;null" json:"operator_package_name"`
}

type Cluster struct {
	ID                  uint      `json:"id"`
	CreatedAt           time.Time `json:"createdat"`
	ClusterRequestID    uint      `json:"cluster_request_id"`
	Name                string    `json:"name"`
	ConfigPath          string    `json:"configPath"`
	PrometheusServerUrl string    `gorm:"default:null;" json:"prometheus_server_url"`
}

type Insight struct {
	Start int64 `json:"start_time"`
	End   int64 `json:"end_time"`
}

type Resource struct {
	gorm.Model
	Name   string `gorm:"size:255;not null;" json:"name"`
	Cores  uint64 `gorm:"not null;" json:"cores"`
	Memory uint64 `gorm:"not null;" json:"memory"`
}

type HelmEnvironment struct {
	gorm.Model
	Name          string       `gorm:"size:255;not null;" json:"name"`
	Application   *Application `gorm:"foreignkey:ApplicationID" json:"application" `
	ApplicationID uint64       `gorm:"default:0" json:"application_id"`
}

type Plugin struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type Project struct {
	gorm.Model
	Name           string       `gorm:"size:255;not null;" json:"name"`
	Description    string       `gorm:"size:1024;null;" json:"description"`
	Organization   Organization `gorm:"size:255;not null;" json:"organization"`
	OrganizationID uint64       `gorm:"default:0" json:"organization_id"`
}

type Organization struct {
	gorm.Model
	Name string `gorm:"size:255;not null;" json:"name"`
}

func (m Insight) StartTime() time.Time {
	return time.Unix(0, m.Start*int64(time.Second))
}
func (m Insight) EndTime() time.Time {
	return time.Unix(0, m.End*int64(time.Second))
}

type EnvironmentInterface interface {
	GetByID(eid uint64) (*Environment, error)
	GetByHelmID(eid uint64) (*Environment, error)
	GetClusterByID(pid uint64) (*Cluster, error)
	GetByNameAndClusterID(cid uint64, packageName string) (*OperatorRequest, error)
}

type ActivityInterface interface {
	SaveActivity(apiServerUrl string, data []byte) error
}
