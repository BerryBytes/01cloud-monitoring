package controllers

import (
	"net/http"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (ctrl Controller) GetPodLabels(c *gin.Context) {
	id := c.Param("id")
	name := c.Param("podname")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	logrus.Info("config path :: ", env.Application.Cluster.ConfigPath)
	clientset, err := utils.NewClientSet(env.Application.Cluster.ConfigPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	client = repository.Client{
		Clientset: clientset,
	}
	data, err := repository.GetPodAnnotationsAndLabels(namespace, name, client)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}
	utils.SuccessResponse(c, data)
}

func (ctrl Controller) UpdatePodLabels(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	podName := c.Param("podname")
	logrus.Info("podname :: ", podName)
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	request := &models.PodLabels{}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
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
	request.Namespace = namespace
	request.Name = podName
	res, err := repository.UpdatePodAnnotationsAndLabels(request, client)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, res)
}
