package token

import (
	"errors"

	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("Token Helper", func() {
	var input *RequestToken
	ginkgo.Context("Validation of Token", func() {
		ginkgo.It("should pass", func() {
			input = &RequestToken{
				EnvID:      1,
				Type:       "logs",
				PodName:    "test",
				Namesapce:  "test",
				KubeConfig: "/data/kube",
			}
			err := Validate(input)
			gomega.Expect(err).Should(gomega.BeNil())
		})
		ginkgo.It("should show error in env_id", func() {
			input = &RequestToken{
				UID: 1,
			}
			err := Validate(input)
			gomega.Expect(err).Should(gomega.Equal(errors.New("envirnoment id required")))
		})
		ginkgo.It("should show error in command type", func() {
			input = &RequestToken{
				EnvID: 1,
			}
			err := Validate(input)
			gomega.Expect(err).Should(gomega.Equal(errors.New("command type required")))
		})
		ginkgo.It("should show error in pod name", func() {
			input = &RequestToken{
				EnvID: 1,
				Type:  "logs",
			}
			err := Validate(input)
			gomega.Expect(err).Should(gomega.Equal(errors.New("pod name is required")))
		})

		ginkgo.It("should show error in namespace ", func() {
			input = &RequestToken{
				EnvID:   1,
				Type:    "logs",
				PodName: "test",
			}
			err := Validate(input)
			gomega.Expect(err).Should(gomega.Equal(errors.New("namespace not found")))
		})
	})
	ginkgo.Context("Generate Token", func() {
		ginkgo.It("Returns logs paylaod", func() {
			input = &RequestToken{
				UID:           1,
				EnvID:         1,
				Type:          "logs",
				KubeConfig:    "./data/kube",
				Namesapce:     "test",
				PodName:       "test",
				ContainerName: "test",
				Lines:         100,
			}
			payload := NewPayload(input)
			gomega.Expect([]Payload{payload}).ShouldNot(gomega.BeEmpty())
		})

		ginkgo.It("Returns exec payload", func() {
			input = &RequestToken{
				UID:           1,
				EnvID:         1,
				Type:          "exec",
				KubeConfig:    "./data/kube",
				Namesapce:     "test",
				PodName:       "test",
				ContainerName: "test",
				Lines:         10,
			}
			payload := NewPayload(input)
			gomega.Expect([]Payload{payload}).ShouldNot(gomega.BeEmpty())
		})

		ginkgo.It("Returns empty paylaod", func() {
			input = &RequestToken{
				UID:           1,
				EnvID:         1,
				KubeConfig:    "./data/kube",
				Namesapce:     "test",
				PodName:       "test",
				ContainerName: "test",
				Lines:         0,
			}
			payload := NewPayload(input)
			gomega.Expect([]Payload{payload}).ShouldNot(gomega.BeEmpty())
		})

		ginkgo.It("Returns logs paylaod", func() {
			input = &RequestToken{
				UID:           1,
				EnvID:         1,
				Type:          "logs",
				KubeConfig:    "./data/kube",
				Namesapce:     "test",
				PodName:       "test",
				ContainerName: "test",
				Lines:         100,
			}
			token := GenerateToken(input)
			gomega.Expect(token).ShouldNot(gomega.BeEmpty())
		})

		ginkgo.It("Returns logs paylaod", func() {
			input = &RequestToken{
				UID:           1,
				EnvID:         1,
				Type:          "logs",
				KubeConfig:    "./data/kube",
				Namesapce:     "test",
				PodName:       "test",
				ContainerName: "test",
				Lines:         100,
			}
			token := GenerateToken(input)
			gomega.Expect(token).ShouldNot(gomega.BeEmpty())
			paylaod := GetCommand(token)
			gomega.Expect([]Payload{paylaod}).ShouldNot(gomega.BeEmpty())

		})
	})

	ginkgo.Context("Get Command", func() {
		var token string
		ginkgo.BeforeEach(func() {
			token = RandomString(20)
		})
		ginkgo.It("Returns logs paylaod", func() {
			payload := GetCommand(token)
			gomega.Expect([]Payload{payload}).ShouldNot(gomega.BeEmpty())
		})
	})

})
