package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"EmployeeManagementAPI/models"

	"EmployeeManagementAPI/config"

	"EmployeeManagementAPI/services"
)

func GetDepartments(c *gin.Context) {

	departments, err := services.GetDepartments()

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{

		"departments": departments,
	})

}

func CreateDepartment(c *gin.Context) {

	var department models.Department

	if err := c.ShouldBindJSON(&department); err != nil {

		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	}

	result, err := services.CreateDepartment(department)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, result)

}

func GetDepartmentByID(c *gin.Context) {

	id := c.Param("id")

	var department models.Department

	result := config.DB.First(&department, id)

	if result.Error != nil {

		c.JSON(404, gin.H{

			"message": "Department not found",
		})

		return
	}

	c.JSON(200, department)

}

func UpdateDepartment(c *gin.Context) {

	id := c.Param("id")

	department, err := services.GetDepartmentByID(id)

	if err != nil {

		c.JSON(404, gin.H{
			"message": "Department not found",
		})

		return
	}

	if err := c.ShouldBindJSON(&department); err != nil {

		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	}

	result, err := services.UpdateDepartment(department)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, result)

}

func DeleteDepartment(c *gin.Context) {

	id := c.Param("id")

	department, err := services.GetDepartmentByID(id)

	if err != nil {

		c.JSON(404, gin.H{
			"message": "Department not found",
		})

		return
	}

	err = services.DeleteDepartment(department)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{

		"message": "Department deleted successfully",
	})

}
