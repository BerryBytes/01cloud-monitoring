package controllers

import (
	"log"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils/middleware"
	store "github.com/berrybytes/01cloud-store"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"github.com/gin-gonic/gin"
)

var (
	base = adapter.BaseRepo{}
)

type Controller struct {
	Repo  models.EnvironmentInterface
	Store store.StoreInterface
}

// Router is routing settings
func Router() *gin.Engine {
	controller := Controller{}
	controller.Store = store.NewStore()
	err := base.Initialize()
	db := repository.NewRepo(base.DB)
	controller.Repo = db
	if err != nil {
		log.Panic("unable to pg connection :: ", err)
	}
	return GetRoutes(controller)
}
func GetRoutes(controller Controller) *gin.Engine {
	r := gin.Default()
	r.POST("/monitoring/token", controller.GetToken)
	authRoutes := r.Group("/").Use(middleware.AuthMiddleware(controller.Repo))
	authRoutes.POST("/monitoring/insights/:id", controller.GetEnvironmentInsights)
	authRoutes.GET("/monitoring/podlist/:id", controller.GetPodList)
	authRoutes.GET("/monitoring/containerlist/:id", controller.GetContainerList)
	// authRoutes.GET("/monitoring/containermonitor/:id", controller.GetContainerMonitor)
	authRoutes.GET("/monitoring/events/:id", controller.GetEvents)
	authRoutes.GET("/monitoring/crd", controller.GetCrd)
	authRoutes.GET("/monitoring/vpa/:id", controller.GetVpa)
	authRoutes.POST("/monitoring/restart/:id", controller.RestartPod)
	authRoutes.POST("/monitoring/terminal", controller.GenerateToken)
	authRoutes.GET("/monitoring/podlabels/:id/:podname", controller.GetPodLabels)
	authRoutes.PUT("/monitoring/podlabels/:id/:podname", controller.UpdatePodLabels)
	authRoutes.GET("/monitoring/alerts/:id", controller.ListAlert)
	authRoutes.POST("/monitoring/alerts/:id", controller.CreateAlert)
	authRoutes.DELETE("/monitoring/alerts/:id", controller.DeleteAlert)
	authRoutes.GET("/monitoring/templates/:id", controller.ListTemplates)
	authRoutes.GET("/monitoring/templates/:id/:template", controller.TemplateDetail)
	authRoutes.POST("/monitoring/templates/:id/:template", controller.InstallTemplate)
	authRoutes.PUT("/monitoring/templates/:id/:template", controller.UpdateTemplateRule)
	authRoutes.DELETE("/monitoring/templates/:id/:template", controller.UninstallTemplate)
	authRoutes.GET("/monitoring/alert-status/:id", controller.AlertRulesDashboard)
	authRoutes.GET("/monitoring/alert-history/:id", controller.ListAlertHistory)
	r.Use(middleware.SetServerMiddlewareAuthentication()).POST("/monitoring/tenants/:cid", controller.CreateTenant)
	r.Use(middleware.SetServerMiddlewareAuthentication()).GET("/monitoring/tenants/:cid", controller.GetTenantDetail)
	r.Use(middleware.SetServerMiddlewareAuthentication()).DELETE("/monitoring/uninstall-alerts/:id", controller.UninstallAllAlertsTemplate)
	return r
}
