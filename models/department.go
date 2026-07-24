package models

type DepartmentResponse struct {
	Departments []Department `json:"departments"`
}

type Department struct {
	ID uint `gorm:"primaryKey" json:"id"`

	DepartmentName string `gorm:"type:varchar(100);unique;not null" json:"departmentName"`

	Description string `gorm:"type:varchar(255)" json:"description"`
}
