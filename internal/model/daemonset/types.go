package daemonset

import "gorm.io/gorm"

type daemonSetModel struct {
	db *gorm.DB
}

func NewDaemonSetModel(db *gorm.DB) Model {
	return &daemonSetModel{
		db: db,
	}
}
