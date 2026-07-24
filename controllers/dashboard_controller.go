package controllers

import (
	"EmployeeManagementAPI/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// =====================================
// Get Dashboard Data API
// =====================================

func GetDashboard(c *gin.Context) {

	dashboard, err := services.GetDashboardData()

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{

			"error": err.Error(),
		})

		return

	}

	c.JSON(http.StatusOK, dashboard)

}
