package controllers

import (
	"EmployeeManagementAPI/models"
	"EmployeeManagementAPI/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Get All Attendances
// Get All Attendances
func GetAttendances(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)

	role := c.MustGet("role").(string)

	attendances, err := services.GetAttendances(
		userID,
		role,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, attendances)

}

// Get Attendance By ID
func GetAttendanceByID(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Attendance ID",
		})

		return
	}

	attendance, err := services.GetAttendanceByID(uint(id))

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Attendance Not Found",
		})

		return
	}

	c.JSON(http.StatusOK, attendance)
}

// Create Attendance
func CreateAttendance(c *gin.Context) {

	var attendance models.Attendance

	if err := c.ShouldBindJSON(&attendance); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	if role == "Employee" {

		employeeID, err := services.GetEmployeeIDFromUser(userID)

		if err != nil {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		attendance.EmployeeID = employeeID
	}

	if err := services.CreateAttendance(attendance); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Attendance Added Successfully",
		"data":    attendance,
	})
}

// Update Attendance
func UpdateAttendance(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Attendance ID",
		})
		return
	}

	var attendance models.Attendance

	if err := c.ShouldBindJSON(&attendance); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	if role == "Employee" {
		// Employee cannot change status
		attendance.Status = "Present"
	}

	if err := services.UpdateAttendance(
		uint(id),
		attendance,
		userID,
		role,
	); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Attendance Updated Successfully",
	})
}

// Delete Attendance
func DeleteAttendance(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Attendance ID",
		})
		return
	}

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	if err := services.DeleteAttendance(
		uint(id),
		userID,
		role,
	); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Attendance Deleted Successfully",
	})
}
