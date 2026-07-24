package models

import (
	"time"

	"gorm.io/gorm"
)

type Attendance struct {
	gorm.Model

	EmployeeID     uint      `json:"employee_id"`
	AttendanceDate time.Time `json:"attendance_date"`
	CheckIn        string    `json:"check_in"`
	CheckOut       string    `json:"check_out"`
	Status         string    `json:"status"`

	Employee Employee `gorm:"foreignKey:EmployeeID;references:ID" json:"employee"`
}
