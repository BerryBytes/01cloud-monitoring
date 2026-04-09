package controllers

import (
	"net/http"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	"github.com/gin-gonic/gin"
)

func (ctrl Controller) GetEvents(c *gin.Context) {
	id := c.Param("id")
	envType := c.Query("type")
	eid, _ := strconv.ParseUint(id, 10, 32)
	_, namespace, err := ctrl.GetEnv(eid, envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	logs, err := ctrl.Store.Activity().GetActivityLog(namespace, "", 0, 100)
	if err != nil || logs == nil {
		c.JSON(http.StatusNoContent, nil)
		return
	}
	utils.SuccessResponse(c, logs)

}
