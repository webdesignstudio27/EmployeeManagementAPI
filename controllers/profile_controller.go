package controllers

import (
	"EmployeeManagementAPI/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Profile(c *gin.Context) {

	userID := c.MustGet(
		"user_id",
	).(uint)

	employee, err := services.GetProfile(userID)

	if err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "Profile not found",
			},
		)

		return

	}

	c.JSON(
		http.StatusOK,
		employee,
	)

}
