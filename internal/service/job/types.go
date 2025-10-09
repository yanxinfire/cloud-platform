package job

import (
	"github.com/yanxinfire/cloud-platform/config"
	. "github.com/yanxinfire/cloud-platform/internal/model/deployment"

	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
)

type JobService struct {
	k8sCli  *kubernetes.Clientset
	backend Model
}

func NewJobService(db *gorm.DB) Service {
	return &JobService{
		//backend: NewJobModel(db),
		k8sCli: config.K8sCli,
	}
}
