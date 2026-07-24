package config

import (
	"fmt"

	"EmployeeManagementAPI/models"

	"github.com/go-sql-driver/mysql"

	gormmysql "gorm.io/driver/mysql"

	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {

	cfg := mysql.Config{
		User:                 "root",
		Passwd:               "Suvedha@27",
		Net:                  "tcp",
		Addr:                 "127.0.0.1:3306",
		DBName:               "employee_db",
		AllowNativePasswords: true,
		ParseTime:            true,
	}

	database, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	fmt.Println(" Database Connected Successfully!")

	err = database.AutoMigrate(
		&models.User{},
		&models.Employee{},
		&models.Department{},
		&models.Designation{},
		&models.Attendance{},
		&models.Leave{},
		&models.Payroll{},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(" Employee Table Created Successfully!")

	DB = database
}
