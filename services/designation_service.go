package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
)

func GetAllDesignations() ([]models.Designation, error) {
	var designations []models.Designation
	err := config.DB.Find(&designations).Error
	return designations, err
}

func GetDesignationByID(id uint) (models.Designation, error) {
	var designation models.Designation
	err := config.DB.First(&designation, id).Error
	return designation, err
}

func CreateDesignation(designation models.Designation) error {
	return config.DB.Create(&designation).Error
}

func UpdateDesignation(id uint, designation models.Designation) error {
	var old models.Designation

	if err := config.DB.First(&old, id).Error; err != nil {
		return err
	}

	old.Name = designation.Name
	old.Description = designation.Description

	return config.DB.Save(&old).Error
}

func DeleteDesignation(id uint) error {
	return config.DB.Delete(&models.Designation{}, id).Error
}
