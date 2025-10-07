package job

import "gorm.io/gorm"

type jobModel struct {
	db *gorm.DB
}

func NewJobModel(db *gorm.DB) Model {
	return &jobModel{
		db: db,
	}
}
