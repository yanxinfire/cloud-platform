package daemonset

import (
	"github.com/yanxinfire/cloud-platform/config"
	. "github.com/yanxinfire/cloud-platform/internal/model/deployment"

	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
)

type DaemonSetService struct {
	k8sCli  *kubernetes.Clientset
	backend Model
}

func NewDaemonSetService(db *gorm.DB) Service {
	return &DaemonSetService{
		//backend: NewDeploymentModel(db),
		k8sCli: config.K8sCli,
	}
}
