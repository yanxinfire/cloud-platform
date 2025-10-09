package deployment

import "gorm.io/gorm"

type deploymentModel struct {
	db *gorm.DB
}

func NewDeploymentModel(db *gorm.DB) Model {
	return &deploymentModel{
		db: db,
	}
}
