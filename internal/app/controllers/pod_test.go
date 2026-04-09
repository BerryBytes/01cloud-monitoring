package controllers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"time"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"
	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
	"github.com/onsi/gomega/ghttp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	testclient "k8s.io/client-go/kubernetes/fake"
)

var _ = ginkgo.Describe("Pod", func() {
	var (
		server   *ghttp.Server
		path     string
		r        *gin.Engine
		recorder *httptest.ResponseRecorder
		ctrl     Controller
		p        *v1.Pod
		mock     sqlmock.Sqlmock
		db       *gorm.DB
	)
	var testEnv = models.Environment{
		Name:          "Test",
		ApplicationID: 1,
		Application: &models.Application{
			Name:      "app",
			ClusterID: 1,
			Cluster: models.Cluster{
				ConfigPath: "path",
			},
		},
	}
	ginkgo.BeforeEach(func() {
		server = ghttp.NewServer()
		testEnv.ID = 1
		testEnv.Application.ID = 1
		testEnv.Application.Cluster.ID = 1
		db, mock = Database()
		client.Clientset = testclient.NewSimpleClientset()
	})
	ginkgo.Describe("PodList", func() {
		ginkgo.BeforeEach(func() {
			path = "/monitoring/podlist/1"
			server.AppendHandlers(
				ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", path),
				))
		})
		ginkgo.Context("When get request is sent to podlist path", func() {
			ginkgo.BeforeEach(func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", testEnv.ApplicationID, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "path", time.Now(), time.Now()))
				mock.ExpectCommit()
				mock.MatchExpectationsInOrder(false)
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()
			})
			ginkgo.It("Returns the podlist path", func() {
				request, err := http.NewRequest(http.MethodGet, "/monitoring/podlist/1", nil)
				request.Header.Add("x-user-id", "1")
				r.ServeHTTP(recorder, request)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			})
		})
		ginkgo.Context("When get request is sent to podlist path", func() {
			ginkgo.BeforeEach(func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", testEnv.ApplicationID, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "", time.Now(), time.Now()))

				mock.ExpectCommit()
				mock.MatchExpectationsInOrder(false)
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()
			})
			ginkgo.It("Returns the podlist path", func() {
				request, err := http.NewRequest(http.MethodGet, "/monitoring/podlist/1", nil)
				request.Header.Add("x-user-id", "1")
				r.ServeHTTP(recorder, request)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			})
		})
		ginkgo.Context("When error", func() {
			ginkgo.BeforeEach(func() {
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()

			})
			ginkgo.It("Returns the error path", func() {
				request, _ := http.NewRequest(http.MethodGet, "/monitoring/podlist/111", nil)
				request.Header.Add("x-user-id", "1")
				r.ServeHTTP(recorder, request)
				gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusInternalServerError))
			})
		})
	})
	ginkgo.Describe("ContainerList", func() {
		ginkgo.BeforeEach(func() {
			path = "/monitoring/containerlist/1"
			server.AppendHandlers(
				ghttp.CombineHandlers(
					ghttp.VerifyRequest("GET", path),
				))
			clients := testclient.NewSimpleClientset()
			client.Clientset = clients
			p = &v1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "my-pod"}}
			_, err := clients.CoreV1().Pods("-1-1").Create(context.TODO(), p, metav1.CreateOptions{})

			if err != nil {
				log.Printf("error injecting pod add: %v", err)
			}
			db, mock = Database()
		})
		ginkgo.Context("When get request is sent to containerlist path", func() {
			ginkgo.BeforeEach(func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", testEnv.ApplicationID, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "path", time.Now(), time.Now()))
				mock.ExpectCommit()
				mock.MatchExpectationsInOrder(false)
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()
			})
			ginkgo.It("Returns the containerlist path", func() {
				request, err := http.NewRequest(http.MethodGet, "/monitoring/containerlist/1", nil)
				request.Header.Add("x-user-id", "1")
				r.ServeHTTP(recorder, request)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
			})
		})
		ginkgo.Context("When get request is sent to containerlist path", func() {
			ginkgo.BeforeEach(func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", testEnv.ApplicationID, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "", time.Now(), time.Now()))
				mock.ExpectCommit()
				mock.MatchExpectationsInOrder(false)
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()
			})
			ginkgo.It("Returns the containerlist path", func() {
				request, err := http.NewRequest(http.MethodGet, "/monitoring/containerlist/1", nil)
				request.Header.Add("x-user-id", "1")
				q := request.URL.Query()
				q.Add("name", "my-pod")
				request.URL.RawQuery = q.Encode()
				r.ServeHTTP(recorder, request)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
				//gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusInternalServerError))
			})
		})
		ginkgo.Context("When get request is sent to containerlist path", func() {
			ginkgo.BeforeEach(func() {
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", testEnv.ApplicationID, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "", time.Now(), time.Now()))
				mock.ExpectCommit()
				mock.MatchExpectationsInOrder(false)
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()
			})
			ginkgo.It("Returns the containerlist path", func() {
				request, err := http.NewRequest(http.MethodGet, "/monitoring/containerlist/1", nil)
				request.Header.Add("x-user-id", "1")
				q := request.URL.Query()
				q.Add("name", "my-po")
				request.URL.RawQuery = q.Encode()
				r.ServeHTTP(recorder, request)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
				gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusInternalServerError))
			})
		})
		ginkgo.Context("When error", func() {
			ginkgo.BeforeEach(func() {
				repo := repository.NewRepo(db)
				ctrl.Repo = repo
				r = GetRoutes(ctrl)
				recorder = httptest.NewRecorder()
			})
			ginkgo.It("Returns the containerlist path", func() {
				request, _ := http.NewRequest(http.MethodGet, "/monitoring/containerlist/111", nil)
				request.Header.Add("x-user-id", "1")
				r.ServeHTTP(recorder, request)
				gomega.Expect(recorder.Code).Should(gomega.Equal(http.StatusInternalServerError))
			})
		})
	})
})

func Database() (*gorm.DB, sqlmock.Sqlmock) {
	var err error
	_ = os.Setenv("TestDbDriver", "postgres")
	TestDbDriver := os.Getenv("TestDbDriver")
	db, mock, err := sqlmock.New()
	if err != nil {
		panic(err)
	}
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		fmt.Printf("Cannot connect to mock %s database\n", TestDbDriver)
		log.Fatal("This is the error:", err)
	}
	return gormDB, mock
}
