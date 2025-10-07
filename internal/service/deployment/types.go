package deployment

import (
	"github.com/yanxinfire/cloud-platform/config"
	. "github.com/yanxinfire/cloud-platform/internal/model/deployment"

	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
)

type DeploymentService struct {
	k8sCli  *kubernetes.Clientset
	backend Model
}

func NewDeploymentService(db *gorm.DB) Service {
	return &DeploymentService{
		//backend: NewDeploymentModel(db),
		k8sCli: config.K8sCli,
	}
}
