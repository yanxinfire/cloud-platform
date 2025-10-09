package daemonset

import (
	"context"

	"github.com/yanxinfire/cloud-platform/api/types"
)

type Service interface {
	CreateDaemonSet(ctx context.Context, cluster, namespace string,
		createReq *types.CreateDaemonSetRequest) error
	UpdateDaemonSet(ctx context.Context, cluster, namespace, name string,
		updateReq *types.CreateDaemonSetRequest) error
	ListDaemonSets(ctx context.Context, cluster, namespace string) ([]types.SingleDaemonSet, error)
	GetDaemonSet(ctx context.Context, cluster, namespace, name string) (*types.SingleDaemonSet, error)
	DeleteDaemonSet(ctx context.Context, cluster, namespace, name string) error
}
