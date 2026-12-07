package prometheus

import (
	"context"
	"fmt"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/application/utils"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"time"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	log "github.com/sirupsen/logrus"
)

type PrometheusInterface interface {
	CretePrometheusClient(url string) (v1.API, context.Context, func())
	PodAndContainerInsight(insight *models.Insight, environment *models.Environment, monitorType string) (*map[string]interface{}, error)
	GetInsight(insight *models.Insight, environment *models.Environment) (*map[string]interface{}, error)
}

type Prometheus struct {
}

func NewPrometheus() PrometheusInterface {
	return &Prometheus{}
}

func (p Prometheus) CretePrometheusClient(url string) (v1.API, context.Context, func()) {
	client, err := api.NewClient(api.Config{Address: url})
	if err != nil {
		log.Errorf("Error creating client: %v\n", err)
		return nil, nil, func() {}
	}
	v1api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	return v1api, ctx, cancel
}

func (p Prometheus) GetInsight(insight *models.Insight, environment *models.Environment) (*map[string]interface{}, error) {
	podInsight, err := p.PodAndContainerInsight(insight, environment, "pod")
	if err != nil {
		log.Error("error occured in get insight :: ", err)
	}
	containerInsight, err := p.PodAndContainerInsight(insight, environment, "container")
	if err != nil {
		log.Error("error occured in get insight :: ", err)
	}
	return &map[string]interface{}{
		"total_cpu":         environment.Resource.Cores,
		"total_memory":      environment.Resource.Memory,
		"pod_insight":       podInsight,
		"container_insight": containerInsight,
	}, nil
}

func (p Prometheus) PodAndContainerInsight(insight *models.Insight, environment *models.Environment, monitorType string) (*map[string]interface{}, error) {
	v1api, ctx, cancel := p.CretePrometheusClient(environment.Application.Cluster.PrometheusServerUrl)
	defer cancel()
	namespace := utils.GetNamespace(environment)
	difference := insight.End - insight.Start
	var step = time.Hour * 24
	if difference <= (60 * 60) {
		step = time.Minute * 15
	} else if difference <= (60 * 60 * 24) {
		step = time.Hour
	}
	r := v1.Range{
		Start: insight.StartTime(),
		End:   insight.EndTime(),
		Step:  step,
	}
	cpuQuery := fmt.Sprintf(`sum(rate(container_cpu_usage_seconds_total{namespace="%s"}[%vm])) by (%s)`, namespace, step.Minutes(), monitorType)
	cpuUsages, _, _, err := v1api.QueryRange(ctx, cpuQuery, r)
	if err != nil {
		log.Error("error occured getting cpu usage ", err)
	}
	memoryUsages, _, _, err := v1api.QueryRange(ctx, fmt.Sprintf(`sum(container_memory_working_set_bytes{cluster="", namespace="%s", container!="", image!=""}) by (%s)`, namespace, monitorType), r)
	if err != nil {
		log.Error("error occured getting memory usage ", err)
	}
	receivedBandwidth, _, _, err := v1api.QueryRange(ctx, fmt.Sprintf("sum(irate(container_network_receive_bytes_total{namespace=~\"%s\"}[%vm])) by (%s)", namespace, step.Minutes(), monitorType), r)
	if err != nil {
		log.Error("error occured getting receive bandwidth :: ", err)
	}
	transmitedBandwidth, _, _, err := v1api.QueryRange(ctx, fmt.Sprintf("sum(irate(container_network_transmit_bytes_total{namespace=~\"%s\"}[%vm])) by (%s)", namespace, step.Minutes(), monitorType), r)
	if err != nil {
		log.Error("error occured getting transmit bandwidth :: ", err)
	}
	return &map[string]interface{}{
		"memory_usages": memoryUsages,
		"cpu_usages":    cpuUsages,
		"data_transfer": &map[string]interface{}{
			"transfer": transmitedBandwidth,
			"receive":  receivedBandwidth,
		},
	}, nil
}
