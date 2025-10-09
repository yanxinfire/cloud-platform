package daemonset

import (
	"github.com/yanxinfire/cloud-platform/config"
	"k8s.io/client-go/kubernetes"
)

type DaemonSetService struct {
	k8sCli *kubernetes.Clientset
}

func NewDaemonSetService() Service {
	return &DaemonSetService{
		k8sCli: config.K8sCli,
	}
}
