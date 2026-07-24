package main

import (
	"EmployeeManagementAPI/config"

	"EmployeeManagementAPI/services"

	_ "EmployeeManagementAPI/docs"

	"EmployeeManagementAPI/routes"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Employee Management API
// @version 1.0
// @description Employee Management REST API using Go, Gin, GORM and MySQL.
// @host localhost:8081
// @BasePath /

func main() {

	config.ConnectDatabase()

	// Create Default Admin User
	err := services.CreateDefaultAdmin()

	if err != nil {
		panic(err)
	}

	router := gin.Default()

	router.LoadHTMLGlob("templates/*")

	router.Static("/static", "./static")

	router.GET("/", func(c *gin.Context) {

		c.HTML(
			200,
			"login.html",
			nil,
		)

	})

	router.GET("/dashboard", func(c *gin.Context) {

		c.HTML(
			200,
			"dashboard.html",
			nil,
		)

	})

	router.GET("/employee", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	router.GET("/create", func(c *gin.Context) {
		c.HTML(200, "create.html", nil)
	})

	router.GET("/edit", func(c *gin.Context) {
		c.HTML(200, "edit.html", nil)
	})

	router.GET("/department", func(c *gin.Context) {

		c.HTML(200, "department.html", nil)

	})

	router.GET("/department/create", func(c *gin.Context) {

		c.HTML(200, "department_create.html", nil)

	})

	router.GET("/department/edit", func(c *gin.Context) {

		c.HTML(200, "department_edit.html", nil)

	})

	router.GET("/designation", func(c *gin.Context) {
		c.HTML(200, "designation.html", nil)
	})

	router.GET("/designation/create", func(c *gin.Context) {
		c.HTML(200, "designation_create.html", nil)
	})

	router.GET("/designation/edit", func(c *gin.Context) {
		c.HTML(200, "designation_edit.html", nil)
	})

	router.GET("/attendance", func(c *gin.Context) {
		c.HTML(200, "attendance.html", nil)
	})

	router.GET("/attendance/create", func(c *gin.Context) {
		c.HTML(200, "attendance_create.html", nil)
	})

	router.GET("/attendance/edit", func(c *gin.Context) {
		c.HTML(200, "attendance_edit.html", nil)
	})

	router.GET("/leave", func(c *gin.Context) {
		c.HTML(200, "leave.html", nil)
	})

	router.GET("/leave/create", func(c *gin.Context) {
		c.HTML(200, "leave_create.html", nil)
	})

	router.GET("/leave/edit", func(c *gin.Context) {
		c.HTML(200, "leave_edit.html", nil)
	})

	router.GET("/payroll", func(c *gin.Context) {

		c.HTML(200, "payroll.html", nil)

	})

	router.GET("/payroll/create", func(c *gin.Context) {

		c.HTML(200, "payroll_create.html", nil)

	})

	router.GET("/payroll/edit", func(c *gin.Context) {

		c.HTML(200, "payroll_edit.html", nil)

	})

	routes.SetupRoutes(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run(":8081")
}
