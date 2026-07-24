package controllers

import (
	"EmployeeManagementAPI/models"
	"EmployeeManagementAPI/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetDesignations(c *gin.Context) {
	data, err := services.GetAllDesignations()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func GetDesignation(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	data, err := services.GetDesignationByID(uint(id))

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Designation not found"})
		return
	}

	c.JSON(http.StatusOK, data)
}

func CreateDesignation(c *gin.Context) {

	var designation models.Designation

	if err := c.ShouldBindJSON(&designation); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	if err := services.CreateDesignation(designation); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return
	}

	c.JSON(http.StatusCreated, designation)
}

func UpdateDesignation(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var designation models.Designation

	if err := c.ShouldBindJSON(&designation); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	if err := services.UpdateDesignation(uint(id), designation); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Designation Updated Successfully",
	})
}

func DeleteDesignation(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	if err := services.DeleteDesignation(uint(id)); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Designation Deleted Successfully",
	})
}
