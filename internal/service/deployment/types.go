package deployment

import (
	"github.com/yanxinfire/cloud-platform/config"
	"k8s.io/client-go/kubernetes"
)

type DeploymentService struct {
	k8sCli *kubernetes.Clientset
}

func NewDeploymentService() Service {
	return &DeploymentService{
		k8sCli: config.K8sCli,
	}
}
