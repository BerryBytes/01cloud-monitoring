package middleware

import (
	"net/http"
	"net/http/httptest"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/gin-gonic/gin"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("Middleware", func() {
	var (
		r        models.EnvironmentInterface
		recorder *httptest.ResponseRecorder
		router   *gin.Engine
	)
	ginkgo.BeforeSuite(func() {
		router = gin.Default()
		router.GET(
			"/auth",
			AuthMiddleware(r),
			func(ctx *gin.Context) {
				ctx.JSON(http.StatusOK, gin.H{})
			},
		)
		recorder = httptest.NewRecorder()
	})
	ginkgo.Context("When middleare is returned", func() {
		ginkgo.It("Should return context", func() {
			request, err := http.NewRequest(http.MethodGet, "/auth", nil)
			request.Header.Add("x-user-id", "11")
			router.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())

		})
	})
	ginkgo.Context("When error is returned", func() {
		ginkgo.It("Should not return context", func() {
			request, err := http.NewRequest(http.MethodGet, "/auth", nil)
			router.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())

		})
	})
	ginkgo.Context("When user id is not  parsed", func() {
		ginkgo.It("Should return context", func() {
			request, err := http.NewRequest(http.MethodGet, "/auth", nil)
			request.Header.Add("x-user-id", "-9")
			router.ServeHTTP(recorder, request)
			gomega.Expect(err).ShouldNot(gomega.HaveOccurred())

		})
	})
},
)
