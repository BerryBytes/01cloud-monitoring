package models

import (
	"io"
	"time"
)

type Rule struct {
	Alert       string            `json:"alert,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Expr        string            `json:"expr,omitempty"`
	For         string            `json:"for,omitempty"`
	Disabled    bool              `json:"disabled"`
	Labels      map[string]string `json:"labels,omitempty"`
	State       string            `json:"state,omitempty"`
}

type TemplateDetailResp struct {
	IsInstalled bool   `json:"is_installed"`
	Template    string `json:"template"`
	Rules       []Rule `json:"rules"`
}

type TemplateListResp struct {
	IsInstalled bool   `json:"is_installed"`
	Template    string `json:"template"`
}

type TemplateRequest struct {
	TemplateName string            `json:"template_name,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

type TenantResponse struct {
	TenantName string `json:"tenant_name"`
	Password   string `json:"password"`
}

type RuleRequest struct {
	Alert       string            `json:"alert"`
	Expr        string            `json:"expr"`
	For         string            `json:"for"`
	Annotations map[string]string `json:"annotations"`
	Disabled    bool              `json:"disabled"`
	Labels      map[string]string `json:"labels"`
}

type Alert struct {
	Email          string `json:"email,omitempty"`
	Slack          string `json:"slack,omitempty"`
	Webhook        string `json:"webhook,omitempty"`
	GroupInterval  string `json:"group_interval,omitempty"`
	GroupWait      string `json:"group_wait,omitempty"`
	RepeatInterval string `json:"repeat_interval,omitempty"`
	ResolveTimeout string `json:"resolve_timeout,omitempty"`
}

type HttpRequest struct {
	Method       string    `json:"Method"`
	Endpoint     string    `json:"endpoint"`
	Body         io.Reader `json:"body"`
	Token        string    `json:"token"`
	ResponseCode int       `json:"respone_code"`
}

type AlertManagerLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RulesDashboard struct {
	Disabled int                  `json:"disabled"`
	Pending  int                  `json:"pending"`
	Firing   int                  `json:"firing"`
	Inactive int                  `json:"inactive"`
	Total    int                  `json:"total"`
	Data     []RulesDashboardData `json:"data"`
}

type RulesDashboardData struct {
	Template  string   `json:"template"`
	RuleNames []string `json:"rule_names"`
}

type AlertHistoryResponse struct {
	ID          uint        `json:"id"`
	CreatedAt   time.Time   `json:"created_at"`
	Status      string      `json:"status"`
	Pod         string      `json:"pod"`
	Namespace   string      `json:"namespace"`
	AlertName   string      `json:"alert_name"`
	Description string      `json:"description"`
	Summary     string      `json:"summary"`
	RawData     interface{} `json:"raw_data"`
}

type AlertHistoryListResponse struct {
	Data  []AlertHistoryResponse `json:"data"`
	Count int                    `json:"count"`
	Page  int                    `json:"page"`
	Size  int                    `json:"size"`
}

type AlertListRequest struct {
	Page          int    `form:"page"`
	Size          int    `form:"size"`
	SortColumn    string `form:"sort_column"`
	SortDirection string `form:"sort_direction"`
	StartDate     string `form:"start_date"`
	EndDate       string `form:"end_date"`
}
