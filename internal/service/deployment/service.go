package deployment

import (
	"context"

	"github.com/yanxinfire/cloud-platform/api/types"
)

type Service interface {
	CreateDeployment(ctx context.Context, cluster, namespace string,
		createReq *types.CreateDeploymentRequest) error
	UpdateDeployment(ctx context.Context, cluster, namespace, name string,
		updateReq *types.CreateDeploymentRequest) error
	ListDeployments(ctx context.Context, cluster, namespace string) ([]types.SingleDeployment, error)
	GetDeployment(ctx context.Context, cluster, namespace, name string) (*types.SingleDeployment, error)
	DeleteDeployment(ctx context.Context, cluster, namespace, name string) error
}
