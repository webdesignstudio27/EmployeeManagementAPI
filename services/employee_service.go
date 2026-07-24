package services

import (
	"strings"

	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"

	"golang.org/x/crypto/bcrypt"
)

func GetEmployees() ([]models.Employee, error) {

	var employees []models.Employee

	result := config.DB.
		Preload("Department").
		Preload("Designation").
		Find(&employees)

	return employees, result.Error
}

func GetEmployeeByID(id string) (models.Employee, error) {

	var employee models.Employee

	result := config.DB.
		Preload("Department").
		Preload("Designation").
		First(&employee, id)

	return employee, result.Error
}

func CreateEmployee(employee models.Employee) (models.Employee, error) {

	// Create Employee
	result := config.DB.Create(&employee)

	if result.Error != nil {
		return employee, result.Error
	}

	// Generate Username
	username := strings.ToLower(employee.Name)
	username = strings.ReplaceAll(username, " ", "")

	// Generate Password
	defaultPassword := username + "@123"

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(defaultPassword),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return employee, err
	}

	// Create User Account
	user := models.User{

		Username: username,

		Password: string(hashedPassword),

		Role: "Employee",

		EmployeeID: &employee.ID,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return employee, err
	}

	return employee, nil
}

func UpdateEmployee(employee models.Employee) (models.Employee, error) {

	result := config.DB.Model(&models.Employee{}).
		Where("id = ?", employee.ID).
		Updates(map[string]interface{}{

			"name": employee.Name,

			"email": employee.Email,

			"department_id": employee.DepartmentID,

			"designation_id": employee.DesignationID,

			"salary": employee.Salary,
		})

	if result.Error != nil {

		return employee, result.Error

	}

	// Reload updated employee with relations

	config.DB.
		Preload("Department").
		Preload("Designation").
		First(&employee, employee.ID)

	return employee, nil
}

func DeleteEmployee(employee models.Employee) error {

	// Delete User
	config.DB.
		Where("employee_id = ?", employee.ID).
		Delete(&models.User{})

	// Delete Employee
	result := config.DB.Delete(&employee)

	return result.Error
}
