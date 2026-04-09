package controllers

// import (
// 	"net/http"
// 	"net/http/httptest"
// 	"regexp"
// 	"time"

// 	mockdb "github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/mock"
// 	"github.com/BerryBytes/01cloud-monitoring/internal/app/adapter/repository"

// 	"github.com/golang/mock/gomock"
// 	"github.com/sirupsen/logrus"

// 	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"

// 	"github.com/DATA-DOG/go-sqlmock"
// 	"github.com/gin-gonic/gin"
// 	. "github.com/onsi/ginkgo"
// 	. "github.com/onsi/gomega"
// 	"github.com/onsi/gomega/ghttp"
// 	"gorm.io/gorm"
// )

// var _ = Describe("Pod", func() {
// 	var (
// 		server     *ghttp.Server
// 		path       string
// 		r          *gin.Engine
// 		recorder   *httptest.ResponseRecorder
// 		ctrl       Controller
// 		mock       sqlmock.Sqlmock
// 		db         *gorm.DB
// 		t          gomock.TestReporter
// 		controller *gomock.Controller
// 	)
// 	var testEnv = models.Environment{
// 		Name:          "Test",
// 		ApplicationID: 1,
// 		Application: &models.Application{
// 			Name:      "app",
// 			ClusterID: 1,
// 			Cluster: models.Cluster{
// 				ConfigPath: "path",
// 			},
// 		},
// 	}
// 	BeforeEach(func() {
// 		server = ghttp.NewServer()
// 		testEnv.ID = 1
// 		testEnv.Application.ID = 1
// 		testEnv.Application.Cluster.ID = 1
// 		db, mock = Database()
// 		controller = gomock.NewController(t)
// 	})

// 	Describe("PodList", func() {
// 		logs := []map[string]interface{}{
// 			{
// 				"value": "logs",
// 			},
// 		}
// 		BeforeEach(func() {
// 			path = "/monitoring/events/1"
// 			server.AppendHandlers(
// 				ghttp.CombineHandlers(
// 					ghttp.VerifyRequest("GET", path),
// 				))
// 		})
// 		Context("When get request is sent to events path", func() {
// 			BeforeEach(func() {
// 				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "environments"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "application_id", "created_at", "updated_at"}).AddRow(1, "Test", testEnv.ApplicationID, time.Now(), time.Now()))
// 				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "applications"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cluster_id", "created_at", "updated_at"}).AddRow(1, "app", 1, time.Now(), time.Now()))
// 				mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clusters"`)).WillReturnRows(sqlmock.NewRows([]string{"id", "config_path", "created_at", "updated_at"}).AddRow(1, "path", time.Now(), time.Now()))
// 				mock.ExpectCommit()
// 				mock.MatchExpectationsInOrder(false)
// 				repo := repository.NewRepo(db)
// 				ctrl.Repo = repo
// 			})
// 			It("Returns the events path", func() {
// 				store := mockdb.NewMockFirestoreInterface(controller)
// 				logrus.Println("storecontroller", store)
// 				r = GetRoutes(ctrl)
// 				store.EXPECT().GetEventsFirestore("-1-1").Times(1).Return(logs, nil)
// 				recorder = httptest.NewRecorder()
// 				request, _ := http.NewRequest(http.MethodGet, "/monitoring/events/1", nil)
// 				request.Header.Add("x-user-id", "1")
// 				r.ServeHTTP(recorder, request)
// 				Expect(recorder.Code).Should(Equal(http.StatusOK))

// 			})
// 		})
// 		Context("When error", func() {
// 			BeforeEach(func() {
// 				repo := repository.NewRepo(db)
// 				ctrl.Repo = repo
// 				r = GetRoutes(ctrl)
// 				recorder = httptest.NewRecorder()

// 			})
// 			It("Returns the error path", func() {
// 				request, _ := http.NewRequest(http.MethodGet, "/monitoring/events/111", nil)
// 				request.Header.Add("x-user-id", "1")
// 				r.ServeHTTP(recorder, request)
// 				Expect(recorder.Code).Should(Equal(http.StatusInternalServerError))
// 			})
// 		})
// 	})

// })
