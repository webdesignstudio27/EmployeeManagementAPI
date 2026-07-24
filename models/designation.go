package models

import "gorm.io/gorm"

type DesignationResponse struct {
	Designations []Designation `json:"designations"`
}

type Designation struct {
	gorm.Model

	Name string `gorm:"type:varchar(100);unique;not null" json:"name"`

	Description string `gorm:"type:varchar(255)" json:"description"`
}
