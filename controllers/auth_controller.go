package controllers

import (
	"EmployeeManagementAPI/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// =====================================
// Login API
// =====================================

func Login(c *gin.Context) {

	var request struct {
		Username string `json:"username"`

		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{

			"error": err.Error(),
		})

		return

	}

	response, err := services.Login(
		request.Username,
		request.Password,
	)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{

			"error": err.Error(),
		})

		return

	}

	c.JSON(http.StatusOK, gin.H{

		"message": "Login Successfully",

		"token": response.Token,

		"user": response.User,
	})

}
