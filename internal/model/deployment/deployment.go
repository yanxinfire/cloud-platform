package deployment

import (
	"context"

	"gorm.io/gorm"
)

func (m *deploymentModel) Method1(ctx context.Context) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		return err
	})
}
