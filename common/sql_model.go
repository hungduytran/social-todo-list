package common

import "time"

type SQLModel struct {
	Id         int        `json:"id" gorm:"column:id"`
	Created_at *time.Time `json:"created_At" gorm:"column:created_at"`
	Updated_at *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at"`
}
