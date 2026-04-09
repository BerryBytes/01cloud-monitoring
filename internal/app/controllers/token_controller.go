package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils/token"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"github.com/gin-gonic/gin"
)

var activityInterface = repository.NewActivity()

func (ctrl Controller) GenerateToken(c *gin.Context) {
	envType := c.Query("type")
	uid, err := strconv.ParseUint(c.GetHeader("x-user-id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, utils.ErrorResponse(err))
		return
	}
	input := &token.RequestToken{}
	if err := c.ShouldBindJSON(input); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	env, namespace, err := ctrl.GetEnv(uint64(input.EnvID), envType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}
	input.UID = uint(uid)
	input.KubeConfig = env.Application.Cluster.ConfigPath
	input.Namesapce = namespace
	err = token.Validate(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	generaredtoken := token.GenerateToken(input)
	if input.Type == "exec" {
		err := saveActivity(uid, input, env)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
			return
		}
	}
	utils.SuccessResponse(c, map[string]interface{}{
		"url": fmt.Sprintf("%s?token=%s", os.Getenv("TERMINAL_URL"), generaredtoken),
	})
}

func (ctrl Controller) GetToken(c *gin.Context) {
	type GetToken struct {
		Token string `json:"token"`
	}
	getToken := &GetToken{}
	if err := c.ShouldBindJSON(getToken); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}
	data := token.GetCommand(getToken.Token)
	c.JSON(http.StatusOK, data)
}

func saveActivity(uid uint64, input *token.RequestToken, env *models.Environment) error {
	activity := map[string]interface{}{
		"user_id":        uid,
		"project_id":     env.Application.ProjectID,
		"application_id": env.ApplicationID,
		"environment_id": env.ID,
		"action":         "open",
		"module":         "webshell",
		"active":         true,
		"remarks":        input.PodName,
		"extras":         "for container " + input.ContainerName,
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
