package utils

import (
	"fmt"
	"net/http"
	"os"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/gin-gonic/gin"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/client/clientset/clientset/typed/apiextensions/v1"
	vpa "k8s.io/autoscaler/vertical-pod-autoscaler/pkg/client/clientset/versioned"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	metrics "k8s.io/metrics/pkg/client/clientset/versioned"
)

func NewClientSet(kubeconfig string) (*kubernetes.Clientset, error) {
	if kubeconfig != "" {
		if _, err := os.Stat(kubeconfig); err != nil {
			return nil, fmt.Errorf("cluster config not exits. %s", kubeconfig)
		}
	}
	config, err := getRestConfig(kubeconfig)
	if err != nil {
		return nil, err
	}
	return newK8sClient(config)

}

func NewMetricsClientSet(kubeconfig string) (*metrics.Clientset, error) {
	config, err := getRestConfig(kubeconfig)
	if err != nil {
		return nil, err
	}
	return newMetricsClient(config)

}

func NewVpaClientSet(kubeconfig string) (*vpa.Clientset, error) {
	if kubeconfig != "" {
		if _, err := os.Stat(kubeconfig); err != nil {
			return nil, fmt.Errorf("cluster config not exits. %s", kubeconfig)
		}
	}
	config, err := getRestConfig(kubeconfig)
	if err != nil {
		return nil, err
	}
	return newVpaClient(config)
}

func NewCrdClientSet(kubeconfig string) (*apiextensionsv1.ApiextensionsV1Client, error) {
	if kubeconfig != "" {
		if _, err := os.Stat(kubeconfig); err != nil {
			return nil, fmt.Errorf("cluster config not exits. %s", kubeconfig)
		}
	}
	config, err := getRestConfig(kubeconfig)
	if err != nil {
		return nil, err
	}
	return newCrdClient(config)

}

func getRestConfig(kubeconfig string) (*rest.Config, error) {
	return clientcmd.BuildConfigFromFlags("", kubeconfig)
}

func newK8sClient(config *rest.Config) (*kubernetes.Clientset, error) {
	return kubernetes.NewForConfig(config)
}

func newMetricsClient(config *rest.Config) (*metrics.Clientset, error) {
	return metrics.NewForConfig(config)
}

func newVpaClient(config *rest.Config) (*vpa.Clientset, error) {
	return vpa.NewForConfig(config)
}

func newCrdClient(config *rest.Config) (*apiextensionsv1.ApiextensionsV1Client, error) {
	httpClient, err := rest.HTTPClientFor(config)
	if err != nil {
		return nil, err
	}
	return apiextensionsv1.NewForConfigAndClient(config, httpClient)
}

func GetAlertManagerClusterId(cluster *models.Cluster) string {
	return fmt.Sprintf("zerone-%d-%d", cluster.ID, cluster.CreatedAt.Unix())
}

func ErrorResponse(err error) map[string]interface{} {
	return map[string]interface{}{
		"message": err.Error(),
		"success": 0,
	}
}

func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, map[string]interface{}{
		"data":    data,
		"message": "Success",
		"success": 1,
	})
}
