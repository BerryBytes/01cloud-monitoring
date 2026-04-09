package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"

	v1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/client/clientset/clientset/typed/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	vpa "k8s.io/autoscaler/vertical-pod-autoscaler/pkg/client/clientset/versioned"
	"k8s.io/client-go/kubernetes"
)

type Client struct {
	Clientset kubernetes.Interface
}

func PodList(namespace string, client Client) (*[]models.Pod, error) {
	globalCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pods, err := client.Clientset.CoreV1().Pods(namespace).List(globalCtx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	podList := []models.Pod{}
	for _, j := range pods.Items {
		if val, ok := j.Annotations["io.kubernetes.job/type"]; ok && (val == "01cloud-jobs" || val == "01cloud-schedule" || val == "01cloud-backup") {
			continue
		}
		containerList := []models.Container{}
		for _, k := range j.Spec.Containers {
			container := models.Container{}
			port, _ := json.Marshal(k)
			err = json.Unmarshal(port, &container)
			if err != nil {
				log.Error(err)
				continue
			}
			containerList = append(containerList, container)
		}
		podLabels, _ := GetPodAnnotationsAndLabels(namespace, j.Name, client)
		podList = append(podList, models.Pod{
			Name:        j.Name,
			Namespace:   j.Namespace,
			Containers:  containerList,
			CreatedAt:   j.CreationTimestamp.Time,
			Labels:      j.Labels,
			Annotations: j.Annotations,
			MatchLabels: podLabels.MatchLabels,
			Status:      j.Status,
		})
	}
	return &podList, nil
}
func ContainerList(namespace string, name string, client Client) (*[]models.Container, error) {
	globalCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pod, err := client.Clientset.CoreV1().Pods(namespace).Get(globalCtx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	containerList := []models.Container{}
	for _, j := range pod.Spec.Containers {
		container := models.Container{}
		port, _ := json.Marshal(j)
		err = json.Unmarshal(port, &container)
		if err != nil {
			log.Error(err)
			continue
		}
		container.CreatedAt = pod.CreationTimestamp.Time
		containerList = append(containerList, container)
	}
	return &containerList, nil
}

func VpaRecommendation(namespace, deployment string, client *vpa.Clientset) (*models.Vpa, error) {
	ctx := context.Background()
	getVpa, err := client.AutoscalingV1().VerticalPodAutoscalers(namespace).Get(ctx, deployment, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	log.Info("getting vpa", getVpa)
	recommendations := getVpa.Status.Recommendation.ContainerRecommendations[0]
	return &models.Vpa{
		ContainerName: recommendations.ContainerName,
		Target: models.VpaResource{
			Cpu:    recommendations.Target.Cpu().String(),
			Memory: recommendations.Target.Memory().String(),
		},
		LowerBound: models.VpaResource{
			Cpu:    recommendations.LowerBound.Cpu().String(),
			Memory: recommendations.LowerBound.Memory().String(),
		},
		UpperBound: models.VpaResource{
			Cpu:    recommendations.UpperBound.Cpu().String(),
			Memory: recommendations.UpperBound.Memory().String(),
		},
		UncappedTarget: models.VpaResource{
			Cpu:    recommendations.UncappedTarget.Cpu().String(),
			Memory: recommendations.UncappedTarget.Memory().String(),
		},
	}, nil
}

func LoggingCrds(clientset *apiextensionsv1.ApiextensionsV1Client, crdName string) (*v1.CustomResourceDefinition, error) {
	crd, err := clientset.CustomResourceDefinitions().Get(context.Background(), crdName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return crd, nil
}

// func ContainerMonitor(env *models.Environment, name string) (*[]models.Usage, error) {
// 	metrics, err := utils.NewMetricsClientSet(env.Application.Cluster.ConfigPath)
// 	if err != nil {
// 		return nil, err
// 	}
// 	globalCtx, cancel := context.WithCancel(context.Background())
// 	defer cancel()
// 	pod, err := metrics.MetricsV1beta1().PodMetricses(utils.GetNamespace(env)).Get(globalCtx, name, metav1.GetOptions{})
// 	if err != nil {
// 		return nil, err
// 	}
// 	usageList := []models.Usage{}
// 	for _, j := range pod.Containers {
// 		usageList = append(usageList, models.Usage{
// 			CPU:    j.Usage.Cpu().String(),
// 			Memory: j.Usage.Memory().String(),
// 		})
// 	}
// 	return &usageList, nil
// }

func GetPodAnnotationsAndLabels(namespace string, name string, client Client) (*models.PodLabels, error) {
	podLabels := models.PodLabels{}
	globalCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pod, err := client.Clientset.CoreV1().Pods(namespace).Get(globalCtx, name, metav1.GetOptions{})
	if err != nil {
		log.Error("error getting pod :: ", err)
		return nil, err
	}
	kind, name := GetDeployAndStsName(pod.OwnerReferences)
	if kind == "statefulset" {
		sts, err := client.Clientset.AppsV1().StatefulSets(namespace).Get(globalCtx, name, metav1.GetOptions{})
		if err != nil {
			log.Info("error getting sts :: ", err)
			return nil, err
		}
		podLabels.MatchLabels = sts.Spec.Selector.MatchLabels
	}
	if kind == "deployment" {
		deploy, err := client.Clientset.AppsV1().Deployments(namespace).Get(globalCtx, name, metav1.GetOptions{})
		if err != nil {
			log.Info("error getting deployment :: ", err)
			return nil, err
		}
		podLabels.MatchLabels = deploy.Spec.Selector.MatchLabels
	}
	podLabels.Namespace = pod.Namespace
	podLabels.Name = pod.Name
	podLabels.Labels = pod.GetLabels()
	podLabels.Annotations = pod.GetAnnotations()
	return &podLabels, nil
}

func UpdatePodAnnotationsAndLabels(podLabels *models.PodLabels, client Client) (*models.PodLabels, error) {
	updatedLabels := models.PodLabels{}
	namespace := podLabels.Namespace
	name := podLabels.Name
	globalCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pod, err := client.Clientset.CoreV1().Pods(namespace).Get(globalCtx, name, metav1.GetOptions{})
	if err != nil {
		log.Error("get pod error :: ", err)
		return nil, err
	}
	kind, name := GetDeployAndStsName(pod.OwnerReferences)
	if kind == "statefulset" {
		sts, err := client.Clientset.AppsV1().StatefulSets(namespace).Get(globalCtx, name, metav1.GetOptions{})
		if err != nil {
			log.Error("get sts error :: ", err)
			return nil, err
		}
		if !isMapPresent(sts.Spec.Selector.MatchLabels, podLabels.Labels) {
			return nil, errors.New("labels should contain match label fields")
		}
		sts.Spec.Template.Annotations = podLabels.Annotations
		sts.Spec.Template.Labels = podLabels.Labels
		stsUpdate, err := client.Clientset.AppsV1().StatefulSets(namespace).Update(globalCtx, sts, metav1.UpdateOptions{})
		if err != nil {
			log.Error("sts update error :: ", err)
			return nil, err
		}
		updatedLabels.Annotations = stsUpdate.Spec.Template.GetAnnotations()
		updatedLabels.Labels = stsUpdate.Spec.Template.GetLabels()
	}
	if kind == "deployment" {
		deploy, err := client.Clientset.AppsV1().Deployments(namespace).Get(globalCtx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if !isMapPresent(deploy.Spec.Selector.MatchLabels, podLabels.Labels) {
			return nil, errors.New("labels should contain match label fields")
		}
		deploy.Spec.Template.Annotations = podLabels.Annotations
		deploy.Spec.Template.Labels = podLabels.Labels
		deployUpdate, err := client.Clientset.AppsV1().Deployments(namespace).Update(globalCtx, deploy, metav1.UpdateOptions{})
		if err != nil {
			return nil, err
		}
		updatedLabels.Annotations = deployUpdate.Spec.Template.GetAnnotations()
		updatedLabels.Labels = deployUpdate.Spec.Template.GetLabels()
	}
	updatedLabels.Name = pod.Name
	updatedLabels.Namespace = pod.Namespace
	return &updatedLabels, err
}

func RestartPod(namespace, name, restartType string, client Client) error {
	globalCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := client.Clientset.CoreV1().Pods(namespace).Get(globalCtx, name, metav1.GetOptions{})
	logrus.Info("poderr:", err)
	if err == nil {
		logrus.Info("data:")
		if restartType == "force" {
			propagationPolicy := metav1.DeletePropagationBackground
			err = client.Clientset.CoreV1().Pods(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{
				PropagationPolicy: &propagationPolicy,
			})
			if err != nil {
				return err
			}
		} else {
			err = client.Clientset.CoreV1().Pods(namespace).Delete(globalCtx, name, metav1.DeleteOptions{})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func isMapPresent(subMap, targetMap map[string]string) bool {
	for key, subValue := range subMap {
		if targetValue, ok := targetMap[key]; ok {
			if targetValue != subValue {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func GetDeployAndStsName(ownerReferences []metav1.OwnerReference) (string, string) {
	kind := "deployment"
	deployName := ""
	for _, owner := range ownerReferences {
		if owner.Kind == "StatefulSet" {
			kind = "statefulset"
			deployName = owner.Name
			continue
		}
		str := owner.Name
		lastDashIndex := strings.LastIndex(str, "-")
		if lastDashIndex != -1 {
			deployName = str[:lastDashIndex]
		}
	}
	return kind, deployName
}
