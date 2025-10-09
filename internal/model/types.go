package model

import (
	"time"
)

type BaseInfo struct {
	Status    int `gorm:"type:smallint"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserInfo struct {
	Creator string `gorm:"type:varchar(100);"`
	Updater string `gorm:"type:varchar(100);"`
}

type Table1 struct {
	UUID uint32 `gorm:"type:bigint;primarykey"`
	BaseInfo
}

func (t *Table1) TableName() string {
	return "t1"
}
