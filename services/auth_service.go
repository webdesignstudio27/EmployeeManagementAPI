package services

import (
	"EmployeeManagementAPI/config"
	"EmployeeManagementAPI/models"
	"EmployeeManagementAPI/utils"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// =====================================
// Login Response
// =====================================

type LoginResponse struct {
	Token string `json:"token"`

	User models.User `json:"user"`
}

// =====================================
// Create Default Admin
// =====================================

func CreateDefaultAdmin() error {

	var user models.User

	err := config.DB.
		Where("username = ?", "admin").
		First(&user).Error

	// Create Admin if not exists
	if err != nil {

		password, _ := bcrypt.GenerateFromPassword(
			[]byte("admin123"),
			bcrypt.DefaultCost,
		)

		admin := models.User{
			Username: "admin",
			Password: string(password),
			Role:     "Admin",
		}

		if err := config.DB.Create(&admin).Error; err != nil {
			return err
		}
	}

	// Check Employee User
	var employeeUser models.User

	err = config.DB.
		Where("username = ?", "employee").
		First(&employeeUser).Error

	// Employee user already exists
	if err == nil {
		return nil
	}

	// Get first employee
	var employee models.Employee

	if err := config.DB.First(&employee).Error; err != nil {
		return nil
	}

	employeePassword, _ := bcrypt.GenerateFromPassword(
		[]byte("employee123"),
		bcrypt.DefaultCost,
	)

	employeeAccount := models.User{
		Username:   "employee",
		Password:   string(employeePassword),
		Role:       "Employee",
		EmployeeID: &employee.ID,
	}

	return config.DB.Create(&employeeAccount).Error
}

// =====================================
// User Login
// =====================================

func Login(username string, password string) (LoginResponse, error) {

	var user models.User

	err := config.DB.
		Preload("Employee").
		Where("username = ?", username).
		First(&user).Error

	if err != nil {

		return LoginResponse{},
			errors.New("invalid username or password")

	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {

		return LoginResponse{},
			errors.New("invalid username or password")

	}

	token, err := utils.GenerateToken(
		user.ID,
		user.Role,
	)

	if err != nil {

		return LoginResponse{}, err

	}

	return LoginResponse{

		Token: token,

		User: user,
	}, nil

}
