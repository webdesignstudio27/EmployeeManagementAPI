package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
	"errors"
)

// ==============================
// Get All Leaves
// ==============================
func GetLeaves(userID uint, role string) ([]models.Leave, error) {

	var leaves []models.Leave

	// Admin sees all leave records
	if role == "Admin" {

		err := config.DB.
			Preload("Employee").
			Find(&leaves).
			Error

		return leaves, err
	}

	// Employee sees only their own leave records
	employeeID, err := GetEmployeeIDFromUser(userID)

	if err != nil {
		return leaves, err
	}

	err = config.DB.
		Preload("Employee").
		Where("employee_id = ?", employeeID).
		Find(&leaves).
		Error

	return leaves, err
}

// ==============================
// Get Leave By ID
// ==============================
func GetLeaveByID(id uint) (models.Leave, error) {

	var leave models.Leave

	err := config.DB.
		Preload("Employee").
		First(&leave, id).
		Error

	return leave, err
}

// ==============================
// Create Leave
// ==============================
func CreateLeave(leave models.Leave) error {

	return config.DB.Create(&leave).Error

}

// ==============================
// Update Leave
// ==============================
func UpdateLeave(id uint, leave models.Leave) error {

	var oldLeave models.Leave

	if err := config.DB.First(&oldLeave, id).Error; err != nil {
		return err
	}

	oldLeave.EmployeeID = leave.EmployeeID
	oldLeave.LeaveType = leave.LeaveType
	oldLeave.StartDate = leave.StartDate
	oldLeave.EndDate = leave.EndDate
	oldLeave.Reason = leave.Reason
	oldLeave.Status = leave.Status

	return config.DB.Save(&oldLeave).Error
}

// ==============================
// Delete Leave
// ==============================
func DeleteLeave(id uint, userID uint, role string) error {

	var leave models.Leave

	// Find leave record
	if err := config.DB.First(&leave, id).Error; err != nil {
		return err
	}

	// Admin can delete any leave
	if role == "Admin" {

		return config.DB.Delete(&leave).Error

	}

	// Employee can delete only their own leave
	employeeID, err := GetEmployeeIDFromUser(userID)

	if err != nil {
		return err
	}

	if leave.EmployeeID != employeeID {

		return errors.New("you can delete only your own leave request")

	}

	return config.DB.Delete(&leave).Error
}
