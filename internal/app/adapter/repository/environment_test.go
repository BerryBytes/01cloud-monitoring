package repository

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"time"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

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

var testEnv = models.Environment{
	Name: "Test",
	Application: &models.Application{
		Cluster: models.Cluster{
			ConfigPath: "path",
		},
	},
}
var _ = ginkgo.Describe("Pod List", func() {
	var (
		ctrl models.EnvironmentInterface
	)
	ginkgo.BeforeSuite(func() {
		testEnv.ID = 1
		testEnv.Application.Cluster.ID = 1
		db, mock := Database()
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).AddRow(1, "Test", time.Now(), time.Now()))
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "configPath", "created_at", "updated_at"}).AddRow(1, "path", time.Now(), time.Now()))
		mock.ExpectCommit()
		mock.MatchExpectationsInOrder(false)
		repo := NewRepo(db)
		ctrl = repo

	})
	ginkgo.Describe("Getting env", func() {
		ginkgo.Context("When env is not empty", func() {
			ginkgo.It("Should contain env", func() {
				env, _ := ctrl.GetByID(uint64(testEnv.ID))
				gomega.Expect([]*models.Environment{env}).ShouldNot(gomega.BeEmpty())
			})
		})
	})
},
)
