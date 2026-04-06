package models

import "time"

type User struct {
	Id        int       `gorm:"primary key"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Phone     string    `gorm:"size:50;not null" json:"phone"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
