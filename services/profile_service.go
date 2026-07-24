package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

func GetProfile(userID uint) (models.Employee, error) {

	var user models.User

	err := config.DB.
		Preload("Employee").
		First(&user, userID).
		Error

	if err != nil {

		return models.Employee{}, err

	}

	return *user.Employee, nil

}
