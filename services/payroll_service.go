package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

// =====================================
// Get Payrolls
// =====================================
func GetPayrolls(
	userID uint,
	role string,
) ([]models.Payroll, error) {

	var payrolls []models.Payroll

	// ================================
	// Admin
	// View all employee payroll
	// ================================

	if role == "Admin" {

		err := config.DB.
			Preload("Employee").
			Order(
				"year DESC, month DESC",
			).
			Find(&payrolls).
			Error

		return payrolls, err

	}

	// ================================
	// Employee
	// View only own payroll
	// ================================

	employeeID, err :=
		GetEmployeeIDFromUser(userID)

	if err != nil {

		return payrolls, err

	}

	err = config.DB.
		Preload("Employee").
		Where(
			"employee_id = ?",
			employeeID,
		).
		Order(
			"year DESC, month DESC",
		).
		Find(&payrolls).
		Error

	return payrolls, err

}

// =====================================
// Get Payroll By ID
// =====================================
func GetPayrollByID(
	id uint,
) (models.Payroll, error) {

	var payroll models.Payroll

	err :=
		config.DB.
			Preload("Employee").
			Preload("Employee.Department").
			Preload("Employee.Designation").
			First(
				&payroll,
				id,
			).
			Error

	return payroll, err

}

// =====================================
// Create Payroll
// Admin Only
// =====================================
func CreatePayroll(
	payroll models.Payroll,
) error {

	// Net Salary Calculation

	payroll.NetSalary =
		payroll.BasicSalary +
			payroll.Allowance -
			payroll.Deduction

	return config.DB.
		Create(&payroll).
		Error

}

// =====================================
// Update Payroll
// Admin Only
// =====================================
func UpdatePayroll(
	id uint,
	payroll models.Payroll,
) error {

	var oldPayroll models.Payroll

	if err :=
		config.DB.
			First(
				&oldPayroll,
				id,
			).
			Error; err != nil {

		return err

	}

	oldPayroll.EmployeeID =
		payroll.EmployeeID

	oldPayroll.BasicSalary =
		payroll.BasicSalary

	oldPayroll.Allowance =
		payroll.Allowance

	oldPayroll.Deduction =
		payroll.Deduction

	oldPayroll.NetSalary =
		payroll.BasicSalary +
			payroll.Allowance -
			payroll.Deduction

	oldPayroll.Month =
		payroll.Month

	oldPayroll.Year =
		payroll.Year

	oldPayroll.Status =
		payroll.Status

	return config.DB.
		Save(&oldPayroll).
		Error

}

// =====================================
// Delete Payroll
// Admin Only
// =====================================
func DeletePayroll(
	id uint,
) error {

	return config.DB.
		Delete(
			&models.Payroll{},
			id,
		).
		Error

}
