package models

import (
	"time"

	"gorm.io/gorm"
)

type Leave struct {
	gorm.Model

	EmployeeID uint      `json:"employee_id"`
	LeaveType  string    `json:"leave_type" gorm:"type:varchar(100);not null"`
	StartDate  time.Time `json:"start_date"`
	EndDate    time.Time `json:"end_date"`
	Reason     string    `json:"reason" gorm:"type:text"`
	Status     string    `json:"status" gorm:"type:varchar(50);default:'Pending'"`

	Employee Employee `gorm:"foreignKey:EmployeeID;references:ID" json:"employee"`
}

type LeaveResponse struct {
	Leaves []Leave `json:"leaves"`
}
