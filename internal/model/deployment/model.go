package deployment

import (
	"context"
)

type Model interface {
	Method1(ctx context.Context) error
}
