package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (ctrl Controller) CreateTenant(c *gin.Context) {
	id := c.Param("cid")
	cid, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	cluster, err := ctrl.Repo.GetClusterByID(cid)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(cluster)
	data, err := repository.CreateAlertManagerTenant(clusterId)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) GetTenantDetail(c *gin.Context) {
	id := c.Param("cid")
	cid, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	cluster, err := ctrl.Repo.GetClusterByID(cid)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(cluster)
	data, err := repository.GetAlertManagerTenantDetail(clusterId)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) ListTemplates(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	data, err := repository.AlertTemplateList(clusterId, namespace)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) TemplateDetail(c *gin.Context) {
	id := c.Param("id")
	template := c.Param("template")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	data, err := repository.AlertTemplateRulesDetail(clusterId, namespace, template)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) InstallTemplate(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	template := c.Param("template")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	annotations := map[string]string{
		"project_id":        fmt.Sprint(env.Application.ProjectID),
		"project_name":      fmt.Sprint(env.Application.Project.Name),
		"application_id":    fmt.Sprint(env.ApplicationID),
		"application_name":  fmt.Sprint(env.Application.Name),
		"organization_id":   fmt.Sprint(env.Application.Project.Organization.ID),
		"organization_name": fmt.Sprint(env.Application.Project.Organization.Name),
		"cluster_id":        fmt.Sprint(env.Application.ClusterID),
		"cluster_name":      fmt.Sprint(env.Application.Cluster.Name),
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	err = repository.InstallRules(clusterId, namespace, template, annotations)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	uid, err := strconv.ParseUint(c.GetHeader("x-user-id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, utils.ErrorResponse(err))
		return
	}
	err = saveAlertActivity(uid, env, "Installed", template)
	if err != nil {
		logrus.Error("failed to save alert activity log :: ", err)
	}
	utils.SuccessResponse(c, "successfully installed template")
}

func (ctrl Controller) UninstallTemplate(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	template := c.Param("template")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	err = repository.UninstallTemplate(clusterId, namespace, template)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	uid, err := strconv.ParseUint(c.GetHeader("x-user-id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, utils.ErrorResponse(err))
		return
	}
	err = saveAlertActivity(uid, env, "Uninstalled", template)
	if err != nil {
		logrus.Error("failed to save alert activity log :: ", err)
	}
	utils.SuccessResponse(c, "uninstall template process triggered")
}

func (ctrl Controller) UpdateTemplateRule(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	template := c.Param("template")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	request := &models.RuleRequest{}
	if err := c.ShouldBindJSON(request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	err = repository.UpdateRule(clusterId, namespace, template, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, "successfully updated template rule")
}

func (ctrl Controller) ListAlert(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	data, err := repository.AlertList(clusterId, namespace)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) DeleteAlert(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	err = repository.DeleteAlert(clusterId, namespace)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, "successfully deleted alert")
}

func (ctrl Controller) CreateAlert(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	request := &models.Alert{}
	if err := c.ShouldBindJSON(request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	err = repository.CreateAlert(clusterId, namespace, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, "successfully updated alert")
}

func (ctrl Controller) AlertRulesDashboard(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	stateType := c.Query("state_type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	data, err := repository.RulesDashboard(clusterId, namespace, stateType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) UninstallAllAlertsTemplate(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	alertList, err := repository.AlertTemplateList(clusterId, namespace)
	if err != nil {
		logrus.Error("failed to get template list :: ", err)
	}
	if err == nil && alertList != nil {
		for _, template := range *alertList {
			if template.IsInstalled {
				err = repository.UninstallTemplate(clusterId, namespace, template.Template)
				if err != nil {
					logrus.Error("failed to uninstall template :: ", err)
				}
			}
		}
	}
	err = repository.DeleteAlert(clusterId, namespace)
	if err != nil {
		logrus.Error("failed to delete alert :: ", err)
	}
	utils.SuccessResponse(c, "uninstall all template and alert process triggered")
}

func (ctrl Controller) ListAlertHistory(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	var req models.AlertListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	clusterId := utils.GetAlertManagerClusterId(&env.Application.Cluster)
	data, err := repository.GetAlertHistory(clusterId, namespace, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, data)
}

func saveAlertActivity(uid uint64, env *models.Environment, action, template string) error {
	activity := map[string]interface{}{
		"user_id":        uid,
		"project_id":     env.Application.ProjectID,
		"application_id": env.ApplicationID,
		"environment_id": env.ID,
		"action":         action,
		"module":         "alert",
		"active":         true,
		"remarks":        "",
		"extras":         fmt.Sprintf("template %s in environment %s", template, env.Name),
	}
	json_data, err := json.Marshal(activity)
	if err != nil {
		return err
	}
	apiUrl := os.Getenv("API_SERVER_URL") + "/activity/audit?token=" + os.Getenv("API_SECRET")
	err = activityInterface.SaveActivity(apiUrl, json_data)
	if err != nil {
		return err
	}
	return nil
}
