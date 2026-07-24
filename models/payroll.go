package models

import "gorm.io/gorm"

type PayrollResponse struct {
	Payrolls []Payroll `json:"payrolls"`
}

type Payroll struct {
	gorm.Model

	EmployeeID uint `json:"employee_id"`

	BasicSalary float64 `json:"basic_salary"`

	Allowance float64 `json:"allowance"`

	Deduction float64 `json:"deduction"`

	NetSalary float64 `json:"net_salary"`

	Month string `json:"month"`

	Year int `json:"year"`

	Status string `json:"status" gorm:"type:varchar(50);default:'Pending'"`

	Employee Employee `gorm:"foreignKey:EmployeeID;references:ID" json:"employee"`
}
