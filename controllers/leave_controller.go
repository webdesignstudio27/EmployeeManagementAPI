package controllers

import (
	"EmployeeManagementAPI/models"
	"EmployeeManagementAPI/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ======================================
// Get All Leaves
// ======================================
// ======================================
// Get All Leaves
// ======================================

func GetLeaves(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)

	role := c.MustGet("role").(string)

	leaves, err := services.GetLeaves(
		userID,
		role,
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
		leaves,
	)

}

// ======================================
// Get Leave By ID
// ======================================
func GetLeaveByID(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Leave ID",
		})

		return
	}

	leave, err := services.GetLeaveByID(uint(id))

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Leave Not Found",
		})

		return
	}

	c.JSON(http.StatusOK, leave)
}

// ======================================
// Create Leave
// ======================================
func CreateLeave(c *gin.Context) {

	var leave models.Leave

	if err := c.ShouldBindJSON(&leave); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	// Employee can apply leave only for themselves
	if role == "Employee" {

		employeeID, err := services.GetEmployeeIDFromUser(userID)

		if err != nil {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}

		leave.EmployeeID = employeeID
		leave.Status = "Pending"
	}

	if err := services.CreateLeave(leave); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Leave Applied Successfully",
		"data":    leave,
	})
}

// ======================================
// Update Leave
// ======================================
func UpdateLeave(c *gin.Context) {

	role := c.MustGet("role").(string)

	// Employee cannot edit leave
	if role == "Employee" {

		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to edit leave.",
		})

		return
	}

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Leave ID",
		})

		return
	}

	var leave models.Leave

	if err := c.ShouldBindJSON(&leave); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	if err := services.UpdateLeave(uint(id), leave); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Leave Updated Successfully",
	})
}

// ======================================
// Delete Leave
// ======================================
func DeleteLeave(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Leave ID",
		})

		return
	}

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	if err := services.DeleteLeave(uint(id), userID, role); err != nil {

		c.JSON(http.StatusForbidden, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Leave Deleted Successfully",
	})
}
