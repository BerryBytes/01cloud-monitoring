package utils

import (
	"fmt"
	"os"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/sirupsen/logrus"
)

func GetNamespace(input *models.Environment) string {
	namespace := fmt.Sprintf("%s-%d-%d", os.Getenv("GCLOUD_NAMESPACE"), input.ApplicationID, input.ID)
	if input.ParentID > 0 {
		namespace = fmt.Sprintf("%s-%d-%d", os.Getenv("GCLOUD_NAMESPACE"), input.Parent.ApplicationID, input.ParentID)
	}
	return namespace
}

func GetHelmNamespace(environment *models.Environment) string {
	return fmt.Sprintf("%s-%d-%d", os.Getenv("GCLOUD_NAMESPACE"), environment.Application.ID, environment.ID)
}

func GetDeploymentName(input *models.Environment) string {
	return fmt.Sprintf("%s-metadata-%d-%s", os.Getenv("GCLOUD_NAMESPACE"), input.ID, input.Application.Plugin.Name)
}

func GetOperatorNamespace(operator *models.OperatorRequest) string {
	namespace := "operators"
	logrus.Info("oper", operator)
	if !operator.GlobalOperator {
		namespace = fmt.Sprintf("%s-%d", operator.PackageName, operator.ID)
	}
	return namespace
}
