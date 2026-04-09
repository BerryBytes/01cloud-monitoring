package repository

import (
	"context"
	"log"

	"github.com/BerryBytes/01cloud-monitoring/internal/app/models"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	testclient "k8s.io/client-go/kubernetes/fake"
)

var _ = ginkgo.Describe("Pod", func() {
	var (
		clients Client
		p       *corev1.Pod
		d       *appsv1.Deployment
	)
	ginkgo.BeforeEach(func() {
		client := testclient.NewSimpleClientset()
		clients.Clientset = client
		p = &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name: "my-pod",
				OwnerReferences: []metav1.OwnerReference{
					{
						Name: "my-pod-deploy-w23ru",
					},
				},
			},
		}
		d = &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name: "my-pod-deploy",
			},
			Spec: appsv1.DeploymentSpec{
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{},
				},
				Selector: &metav1.LabelSelector{},
			},
		}
		_, err := client.CoreV1().Pods("test-ns").Create(context.TODO(), p, metav1.CreateOptions{})
		if err != nil {
			log.Printf("error injecting pod add: %v", err)
		}
		_, err = client.AppsV1().Deployments("test-ns").Create(context.TODO(), d, metav1.CreateOptions{})
		if err != nil {
			log.Printf("error injecting deploy add: %v", err)
		}

	})
	ginkgo.Describe("Pod List", func() {
		ginkgo.Context("Getting pod", func() {
			ginkgo.It("should contain list", func() {
				var err error
				pod, err := PodList("test-ns", clients)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
				gomega.Expect([]*[]models.Pod{pod}).ShouldNot(gomega.BeEmpty())
			})
		})
	})
	ginkgo.Describe("Container List", func() {
		ginkgo.Context("Getting container", func() {
			ginkgo.It("should contain list", func() {
				var err error
				container, err := ContainerList("test-ns", "my-pod", clients)
				gomega.Expect(err).ShouldNot(gomega.HaveOccurred())
				gomega.Expect([]*[]models.Container{container}).ShouldNot(gomega.BeEmpty())
			})
		})
		ginkgo.Context("Getting empty container", func() {
			ginkgo.It("should not contain list", func() {
				var err error
				_, err = ContainerList("test-ns", "pod", clients)
				gomega.Expect(err).Should(gomega.HaveOccurred())
			})
		})
	})
})
