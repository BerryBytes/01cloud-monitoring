package models

import "time"

type Container struct {
	Name           string                   `json:"name"`
	Status         string                   `json:"status"`
	Image          string                   `json:"image"`
	Ports          []map[string]interface{} `json:"ports"`
	Resources      map[string]interface{}   `json:"resources"`
	Command        []string                 `json:"command"`
	LivenessProbe  map[string]interface{}   `json:"livenessProbe"`
	ReadinessProbe map[string]interface{}   `json:"readinessProbe"`
	VolumeMounts   []map[string]interface{} `json:"volumeMounts"`
	CreatedAt      time.Time                `json:"created_at"`
}

type Usage struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}
