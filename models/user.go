package models

import "gorm.io/gorm"

type User struct {
	gorm.Model

	Username string `json:"username" gorm:"unique;not null"`

	Password string `json:"password" gorm:"not null"`

	Role string `json:"role" gorm:"not null"`

	EmployeeID *uint `json:"employee_id"`

	Employee *Employee `gorm:"foreignKey:EmployeeID"`
}
