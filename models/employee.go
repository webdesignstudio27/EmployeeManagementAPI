package models

type EmployeeResponse struct {
	Employees []Employee `json:"employees"`
}

type Employee struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"id"`

	Name string `gorm:"type:varchar(100);not null" json:"name"`

	Email string `gorm:"type:varchar(100);unique;not null" json:"email"`

	DepartmentID uint `json:"department_id"`

	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`

	DesignationID uint `json:"designation_id"`

	Designation Designation `gorm:"foreignKey:DesignationID" json:"designation"`

	Salary float64 `gorm:"type:decimal(10,2);not null" json:"salary"`
}
