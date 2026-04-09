package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"time"

	mockdb "github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/mock"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = ginkgo.Describe("Token Controller Test", func() {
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

	ginkgo.Context("Genereate Token", func() {
		ginkgo.It("should return status ok", func() {
			body = gin.H{
				"env_id":         4838,
				"pod_name":       "zerone-metadata-4838-node-85ff8c8948-78pvd",
				"type":           "exec",
				"container_name": "node",
				"lines":          50,
				"application_id": 1,
			}
			getMockEnv(mock)
			repo := repository.NewRepo(db)
			ctrl.Repo = repo
			activityStore := mockdb.NewMockActivityInterface(controller)
			activityInterface = activityStore
			activityStore.EXPECT().SaveActivity(gomock.Any(), gomock.All()).Times(1).Return(nil)
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/terminal", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusOK))
		})

		ginkgo.It("should return bad request", func() {
			body = gin.H{
				"env_id":         4838,
				"type":           "exec",
				"container_name": "node",
				"lines":          50,
			}
			getMockEnv(mock)
			repo := repository.NewRepo(db)
			ctrl.Repo = repo
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/terminal", bytes.NewReader(data))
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
			request, _ := http.NewRequest(http.MethodPost, "/monitoring/terminal", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusInternalServerError))
		})
	})

	ginkgo.Context("Get Token", func() {
		ginkgo.It("should return status ok", func() {
			body = gin.H{
				"token": "4am3j48vpdtlcfgn3abz",
			}
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/token", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusOK))
		})

		ginkgo.It("should return bad-request", func() {
			body = gin.H{
				"token": 123,
			}
			r = GetRoutes(ctrl)
			recorder = httptest.NewRecorder()
			data, err := json.Marshal(body)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			request, err := http.NewRequest(http.MethodPost, "/monitoring/token", bytes.NewReader(data))
			request.Header.Add("x-user-id", "1")
			r.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusBadRequest))
		})
	})
})

func getMockEnv(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", 1, time.Now(), time.Now()))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "path", time.Now(), time.Now()))
	mock.ExpectCommit()
	mock.MatchExpectationsInOrder(false)
}
