package controllers

import (
	"net/http"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/sirupsen/logrus"

	"github.com/gin-gonic/gin"
)

var client repository.Client

func (ctrl Controller) GetPodList(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	logrus.Info("config path :: ", env.Application.Cluster.ConfigPath)
	logrus.Info("env", env)
	if env.ServiceType == 4 {
		packageName := env.Application.OperatorPackageName
		opReq, _ := ctrl.Repo.GetByNameAndClusterID(uint64(env.Application.Cluster.ClusterRequestID), packageName)
		logrus.Info("operator request :: ", opReq)
		logrus.Info("package :: ", packageName)
		namespace = utils.GetOperatorNamespace(opReq)
	}
	clientset, err := utils.NewClientSet(env.Application.Cluster.ConfigPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	client = repository.Client{
		Clientset: clientset,
	}
	podList, err := repository.PodList(namespace, client)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}
	utils.SuccessResponse(c, podList)
}

func (ctrl Controller) GetCrd(c *gin.Context) {
	id := c.Query("cluster_id")
	name := c.Query("name")
	cid, _ := strconv.ParseUint(id, 10, 32)
	cluster, err := ctrl.Repo.GetClusterByID(cid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	clientset, err := utils.NewCrdClientSet(cluster.ConfigPath)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse(err))
		return
	}
	crd, err := repository.LoggingCrds(clientset, name)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse(err))
		return
	}
	properties := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties
	if _, ok := properties["spec"]; !ok {
		c.JSON(http.StatusUnprocessableEntity, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, properties["spec"])
}

func (ctrl Controller) GetContainerList(c *gin.Context) {
	name, _ := c.GetQuery("name")
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	clientset, err := utils.NewClientSet(env.Application.Cluster.ConfigPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	client = repository.Client{
		Clientset: clientset,
	}
	containerList, err := repository.ContainerList(namespace, name, client)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, containerList)
}

func (ctrl Controller) RestartPod(c *gin.Context) {
	id := c.Param("id")
	request := &models.RestartPodRequest{}
	if err := c.ShouldBindJSON(request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	logrus.Info("namespace:", namespace, request.Name)
	clientset, err := utils.NewClientSet(env.Application.Cluster.ConfigPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	client = repository.Client{
		Clientset: clientset,
	}
	err = repository.RestartPod(namespace, request.Name, request.RestartType, client)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, "Pod Successfully Restarted")
}

func (ctrl Controller) GetVpa(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	clientset, err := utils.NewVpaClientSet(env.Application.Cluster.ConfigPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	deployment := utils.GetDeploymentName(env)
	recommendation, err := repository.VpaRecommendation(namespace, deployment, clientset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, recommendation)
}

// func (ctrl Controller) GetContainerMonitor(c *gin.Context) {
// 	id := c.Param("id")
// 	eid, _ := strconv.ParseUint(id, 10, 32)
// 	env, err := ctrl.Repo.GetByID(eid)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, err)
// 		return
// 	}
// 	name, _ := c.GetQuery("name")
// 	usageList, err := repository.ContainerMonitor(env, name)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, err)
// 		return
// 	}
// 	c.JSON(http.StatusOK, usageList)
// }

func (ctrl Controller) GetEnv(id uint64, envType string) (*models.Environment, string, error) {
	var env *models.Environment
	var namespace string
	var err error
	if envType == "helm" {
		env, err = ctrl.Repo.GetByHelmID(id)
		if err != nil {
			return nil, "", err
		}
		namespace = utils.GetHelmNamespace(env)
	} else {
		env, err = ctrl.Repo.GetByID(id)
		if err != nil {
			return nil, "", err
		}
		namespace = utils.GetNamespace(env)
	}
	return env, namespace, nil
}
