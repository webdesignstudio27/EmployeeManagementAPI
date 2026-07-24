package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"EmployeeManagementAPI/models"
	"EmployeeManagementAPI/services"
)

// GetEmployees godoc
// @Summary      Get all employees
// @Description  Fetch all employees from database
// @Tags         Employees
// @Accept       json
// @Produce      json
// @Success      200 {object} models.EmployeeResponse
// @Failure      500 {object} map[string]string
// @Router       /employees [get]

func GetEmployees(c *gin.Context) {

	employees, err := services.GetEmployees()

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	response := models.EmployeeResponse{
		Employees: employees,
	}

	c.JSON(200, response)

}

// CreateEmployee godoc
// @Summary      Create employee
// @Description  Add a new employee
// @Tags         Employees
// @Accept       json
// @Produce      json
// @Param        employee  body  models.Employee  true  "Employee Data"
// @Success      201  {object}  models.Employee
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /employees [post]
func CreateEmployee(c *gin.Context) {

	var employee models.Employee

	if err := c.ShouldBindJSON(&employee); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	result, err := services.CreateEmployee(employee)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, result)

}

// GetEmployeeByID godoc
// @Summary      Get employee by ID
// @Description  Fetch employee details using employee ID
// @Tags         Employees
// @Accept       json
// @Produce      json
// @Param        id path int true "Employee ID"
// @Success      200 {object} models.Employee
// @Failure      404 {object} map[string]string
// @Router       /employees/{id} [get]
func GetEmployeeByID(c *gin.Context) {

	id := c.Param("id")

	employee, err := services.GetEmployeeByID(id)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Employee not found",
		})

		return
	}

	c.JSON(http.StatusOK, employee)

}

// UpdateEmployee godoc
// @Summary      Update employee
// @Description  Update existing employee details
// @Tags         Employees
// @Accept       json
// @Produce      json
// @Param        id path int true "Employee ID"
// @Param        employee body models.Employee true "Employee Data"
// @Success      200 {object} models.Employee
// @Failure      400 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Router       /employees/{id} [put]
func UpdateEmployee(c *gin.Context) {

	id := c.Param("id")

	// Get existing employee
	employee, err := services.GetEmployeeByID(id)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Employee not found",
		})

		return
	}

	// Bind request body
	var input models.Employee

	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	// Update fields
	employee.Name = input.Name
	employee.Email = input.Email
	employee.DepartmentID = input.DepartmentID
	employee.DesignationID = input.DesignationID
	employee.Salary = input.Salary

	// Save employee
	updatedEmployee, err := services.UpdateEmployee(employee)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, updatedEmployee)
}

// DeleteEmployee godoc
// @Summary      Delete employee
// @Description  Delete employee using employee ID
// @Tags         Employees
// @Accept       json
// @Produce      json
// @Param        id path int true "Employee ID"
// @Success      200 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Router       /employees/{id} [delete]
func DeleteEmployee(c *gin.Context) {

	id := c.Param("id")

	employee, err := services.GetEmployeeByID(id)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Employee not found",
		})

		return
	}

	err = services.DeleteEmployee(employee)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{

		"message": "Employee deleted successfully",
	})

}
