package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

func GetAttendances(userID uint, role string) ([]models.Attendance, error) {

	var attendance []models.Attendance

	if role == "Admin" {

		err := config.DB.
			Preload("Employee").
			Find(&attendance).
			Error

		return attendance, err

	}

	employeeID, err := GetEmployeeIDFromUser(userID)

	if err != nil {

		return attendance, err

	}

	err = config.DB.
		Preload("Employee").
		Where(
			"employee_id = ?",
			employeeID,
		).
		Find(&attendance).
		Error

	return attendance, err

}

func GetAttendanceByID(id uint) (models.Attendance, error) {

	var attendance models.Attendance

	err := config.DB.
		Preload("Employee").
		First(&attendance, id).Error

	return attendance, err
}

func CreateAttendance(attendance models.Attendance) error {

	return config.DB.Create(&attendance).Error
}

func UpdateAttendance(
	id uint,
	attendance models.Attendance,
	userID uint,
	role string,
) error {

	var oldAttendance models.Attendance

	if err := config.DB.First(&oldAttendance, id).Error; err != nil {
		return err
	}

	if role == "Employee" {

		employeeID, err := GetEmployeeIDFromUser(userID)

		if err != nil {
			return err
		}

		oldAttendance.EmployeeID = employeeID

	} else {

		oldAttendance.EmployeeID = attendance.EmployeeID

	}

	oldAttendance.AttendanceDate = attendance.AttendanceDate
	oldAttendance.CheckIn = attendance.CheckIn
	oldAttendance.CheckOut = attendance.CheckOut
	oldAttendance.Status = attendance.Status

	return config.DB.Save(&oldAttendance).Error
}

func DeleteAttendance(
	id uint,
	userID uint,
	role string,
) error {

	if role == "Admin" {

		return config.DB.Delete(&models.Attendance{}, id).Error

	}

	employeeID, err := GetEmployeeIDFromUser(userID)

	if err != nil {
		return err
	}

	return config.DB.
		Where("id=? AND employee_id=?", id, employeeID).
		Delete(&models.Attendance{}).
		Error
}
