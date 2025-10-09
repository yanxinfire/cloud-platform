package job

import (
	"github.com/yanxinfire/cloud-platform/config"
	"k8s.io/client-go/kubernetes"
)

type JobService struct {
	k8sCli *kubernetes.Clientset
}

func NewJobService() Service {
	return &JobService{
		k8sCli: config.K8sCli,
	}
}
