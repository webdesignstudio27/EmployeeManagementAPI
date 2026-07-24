package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

// =====================================
// Get Payroll For Download
// =====================================

func GetPayrollForDownload(
	id uint,
	userID uint,
	role string,
) (models.Payroll, error) {

	var payroll models.Payroll

	query := config.DB.
		Preload("Employee")

	// ===========================
	// Admin
	// Can download any payroll
	// ===========================

	if role == "Admin" {

		err := query.
			First(&payroll, id).
			Error

		return payroll, err

	}

	// ===========================
	// Employee
	// Can download only own payroll
	// ===========================

	employeeID, err := GetEmployeeIDFromUser(userID)

	if err != nil {

		return payroll, err

	}

	err = query.
		Where(
			"id = ? AND employee_id = ?",
			id,
			employeeID,
		).
		First(&payroll).
		Error

	return payroll, err
}
