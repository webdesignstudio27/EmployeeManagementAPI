package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

func GetDepartments() ([]models.Department, error) {

	var departments []models.Department

	result := config.DB.Find(&departments)

	return departments, result.Error

}

func GetDepartmentByID(id string) (models.Department, error) {

	var department models.Department

	result := config.DB.First(&department, id)

	return department, result.Error

}

func CreateDepartment(department models.Department) (models.Department, error) {

	result := config.DB.Create(&department)

	return department, result.Error

}

func UpdateDepartment(department models.Department) (models.Department, error) {

	result := config.DB.Save(&department)

	return department, result.Error

}

func DeleteDepartment(department models.Department) error {

	result := config.DB.Delete(&department)

	return result.Error

}
