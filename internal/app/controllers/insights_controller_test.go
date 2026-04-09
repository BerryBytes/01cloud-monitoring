package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"

	mockdb "github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/mock"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/golang/mock/gomock"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = ginkgo.Describe("Prometheus Insights", func() {
	var (
		r          *gin.Engine
		recorder   *httptest.ResponseRecorder
		ctrl       Controller
		mock       sqlmock.Sqlmock
		db         *gorm.DB
		body       gin.H
		t          gomock.TestReporter
		controller *gomock.Controller
	)
	ginkgo.BeforeEach(func() {
		db, mock = Database()
		controller = gomock.NewController(t)

	})
	prometheusmetrics := &map[string]interface{}{
		"pod_insight": []string{"1", "2", "3", "4"},
	}
	ginkgo.Context("Get Insights", func() {
		ginkgo.It("should return status ok", func() {
			body = gin.H{
				"start_time": 1647335147,
				"end_time":   1647338747,
			}
			getMockEnv(mock)
			repo := repository.NewRepo(db)
			ctrl.Repo = repo
			store := mockdb.NewMockPrometheusInterface(controller)
			prometheus = store
			store.EXPECT().GetInsight(gomock.Any(), gomock.Any()).Times(1).Return(prometheusmetrics, nil)
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/insights/1", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusOK))
		})

		ginkgo.It("should return bad request", func() {
			body = gin.H{
				"start_time": 1647335147,
				"end_time":   "1647338747",
			}
			getMockEnv(mock)
			repo := repository.NewRepo(db)
			ctrl.Repo = repo
			store := mockdb.NewMockPrometheusInterface(controller)
			prometheus = store
			store.EXPECT().GetInsight(gomock.Any(), gomock.Any()).Times(1).Return(nil, errors.New("error no such host"))
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/insights/1", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusBadRequest))
		})

		ginkgo.It("should return bad request", func() {
			body = gin.H{
				"start_time": 1647335147,
				"end_time":   1647338747,
			}
			getMockEnv(mock)
			repo := repository.NewRepo(db)
			ctrl.Repo = repo
			store := mockdb.NewMockPrometheusInterface(controller)
			prometheus = store
			store.EXPECT().GetInsight(gomock.Any(), gomock.Any()).Times(1).Return(nil, errors.New("error no such host"))
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/insights/1", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusBadRequest))
		})

		ginkgo.It("should return internal server error", func() {
			repo := repository.NewRepo(db.Debug())
			ctrl.Repo = repo
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, _ := http.NewRequest(http.MethodPost, "/monitoring/insights/1", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusInternalServerError))
		})
	})

})
