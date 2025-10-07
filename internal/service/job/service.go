package job

import (
	"context"

	"github.com/yanxinfire/cloud-platform/api/types"
)

type Service interface {
	CreateJob(ctx context.Context, cluster, namespace string,
		createReq *types.CreateJobRequest) error
	UpdateJob(ctx context.Context, cluster, namespace, name string,
		updateReq *types.CreateJobRequest) error
	ListJobs(ctx context.Context, cluster, namespace string) ([]types.SingleJob, error)
	GetJob(ctx context.Context, cluster, namespace, name string) (*types.SingleJob, error)
	DeleteJob(ctx context.Context, cluster, namespace, name string) error
}
