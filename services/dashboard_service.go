package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

// Dashboard Response Structure

type DashboardResponse struct {
	TotalEmployees int64 `json:"total_employees"`

	TotalDepartments int64 `json:"total_departments"`

	TotalDesignations int64 `json:"total_designations"`

	TotalAttendances int64 `json:"total_attendances"`

	TotalLeaves int64 `json:"total_leaves"`

	TotalPayrolls int64 `json:"total_payrolls"`
}

// =====================================
// Get Dashboard Data
// =====================================

func GetDashboardData() (DashboardResponse, error) {

	var dashboard DashboardResponse

	// Employee Count

	if err := config.DB.
		Model(&models.Employee{}).
		Count(&dashboard.TotalEmployees).Error; err != nil {

		return dashboard, err

	}

	// Department Count

	if err := config.DB.
		Model(&models.Department{}).
		Count(&dashboard.TotalDepartments).Error; err != nil {

		return dashboard, err

	}

	// Designation Count

	if err := config.DB.
		Model(&models.Designation{}).
		Count(&dashboard.TotalDesignations).Error; err != nil {

		return dashboard, err

	}

	// Attendance Count

	if err := config.DB.
		Model(&models.Attendance{}).
		Count(&dashboard.TotalAttendances).Error; err != nil {

		return dashboard, err

	}

	// Leave Count

	if err := config.DB.
		Model(&models.Leave{}).
		Count(&dashboard.TotalLeaves).Error; err != nil {

		return dashboard, err

	}

	// Payroll Count

	if err := config.DB.
		Model(&models.Payroll{}).
		Count(&dashboard.TotalPayrolls).Error; err != nil {

		return dashboard, err

	}

	return dashboard, nil

}
