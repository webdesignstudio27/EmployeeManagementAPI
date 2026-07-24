package controllers

import (
	"EmployeeManagementAPI/models"
	"EmployeeManagementAPI/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// =====================================
// Get Payrolls
// Admin -> All Payrolls
// Employee -> Own Payroll
// =====================================

func GetPayrolls(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	payrolls, err := services.GetPayrolls(userID, role)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, models.PayrollResponse{
		Payrolls: payrolls,
	})
}

// =====================================
// Get Payroll By ID
// =====================================

func GetPayrollByID(c *gin.Context) {

	id, err :=
		strconv.Atoi(
			c.Param("id"),
		)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "Invalid Payroll ID",
			},
		)

		return
	}

	payroll, err :=
		services.GetPayrollByID(
			uint(id),
		)

	if err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "Payroll Not Found",
			},
		)

		return

	}

	c.JSON(
		http.StatusOK,
		payroll,
	)

}

// =====================================
// Create Payroll
// Admin Only
// =====================================

func CreatePayroll(c *gin.Context) {

	role :=
		c.MustGet("role").(string)

	if role != "Admin" {

		c.JSON(
			http.StatusForbidden,
			gin.H{
				"error": "Only Admin can create payroll",
			},
		)

		return

	}

	var payroll models.Payroll

	if err :=
		c.ShouldBindJSON(&payroll); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)

		return

	}

	err :=
		services.CreatePayroll(
			payroll,
		)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return

	}

	c.JSON(
		http.StatusCreated,
		gin.H{

			"message": "Payroll Created Successfully",

			"data": payroll,
		},
	)

}

// =====================================
// Update Payroll
// Admin Only
// =====================================

func UpdatePayroll(c *gin.Context) {

	role :=
		c.MustGet("role").(string)

	if role != "Admin" {

		c.JSON(
			http.StatusForbidden,
			gin.H{
				"error": "Only Admin can update payroll",
			},
		)

		return
	}

	id, err :=
		strconv.Atoi(
			c.Param("id"),
		)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "Invalid Payroll ID",
			},
		)

		return

	}

	var payroll models.Payroll

	if err :=
		c.ShouldBindJSON(&payroll); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)

		return

	}

	err =
		services.UpdatePayroll(
			uint(id),
			payroll,
		)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return

	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "Payroll Updated Successfully",
		},
	)

}

// =====================================
// Delete Payroll
// Admin Only
// =====================================

func DeletePayroll(c *gin.Context) {

	role :=
		c.MustGet("role").(string)

	if role != "Admin" {

		c.JSON(
			http.StatusForbidden,
			gin.H{
				"error": "Only Admin can delete payroll",
			},
		)

		return

	}

	id, err :=
		strconv.Atoi(
			c.Param("id"),
		)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "Invalid Payroll ID",
			},
		)

		return

	}

	err =
		services.DeletePayroll(
			uint(id),
		)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return

	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "Payroll Deleted Successfully",
		},
	)

}
