package controllers

import (
	"net/http"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	prometheus_helper "github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils/prometheus"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"github.com/gin-gonic/gin"
)

var prometheus = prometheus_helper.NewPrometheus()

func (ctrl Controller) GetEnvironmentInsights(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	env, _, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	request := &models.Insight{}
	if err := c.ShouldBindJSON(request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	res, err := prometheus.GetInsight(request, env)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	utils.SuccessResponse(c, res)

}
