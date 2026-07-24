package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
	"errors"
)

func GetEmployeeIDFromUser(
	userID uint,
) (uint, error) {

	var user models.User

	err := config.DB.
		First(
			&user,
			userID,
		).
		Error

	if err != nil {

		return 0, err

	}

	if user.EmployeeID == nil {

		return 0, errors.New(
			"employee not linked",
		)

	}

	return *user.EmployeeID, nil

}
