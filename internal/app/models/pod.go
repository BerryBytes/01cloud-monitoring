package models

import (
	"time"
)

type Pod struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Containers  []Container       `json:"containers"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	MatchLabels map[string]string `json:"match_labels"`
	Status      interface{}       `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
}

type Vpa struct {
	ContainerName  string      `json:"container_name"`
	Target         VpaResource `json:"target"`
	LowerBound     VpaResource `json:"lower_bound"`
	UpperBound     VpaResource `json:"upper_bound"`
	UncappedTarget VpaResource `json:"uncapped_target"`
}

type VpaResource struct {
	Cpu    string `json:"cpu"`
	Memory string `json:"memory"`
}

type PodLabels struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	MatchLabels map[string]string `json:"match_labels,omitempty"`
}

type RestartPodRequest struct {
	RestartType string `json:"type"`
	Name        string `json:"name"`
}

type OperatorRequest struct {
	ID               uint   `json:"id"`
	PackageName      string `json:"package_name"`
	GlobalOperator   bool   `json:"global_operator"`
	ClusterRequestID uint64 `json:"cluster_request_id"`
}
