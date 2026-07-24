package controllers

import (
	"EmployeeManagementAPI/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
)

// =====================================
// Download Payroll PDF
// =====================================

func DownloadPayroll(c *gin.Context) {

	userID := c.MustGet("user_id").(uint)
	role := c.MustGet("role").(string)

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Payroll ID",
		})

		return
	}

	payroll, err := services.GetPayrollForDownload(
		uint(id),
		userID,
		role,
	)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Payroll not found",
		})

		return
	}

	// =====================================
	// Generate PDF
	// =====================================

	pdf := gofpdf.New("P", "mm", "A4", "")

	pdf.AddPage()

	pdf.SetFont("Arial", "B", 18)
	pdf.Cell(190, 10, "Employee Payslip")

	pdf.Ln(15)

	pdf.SetFont("Arial", "", 12)

	pdf.Cell(60, 8, "Employee Name")
	pdf.Cell(80, 8, payroll.Employee.Name)

	pdf.Ln(8)

	pdf.Cell(60, 8, "Employee ID")
	pdf.Cell(80, 8, strconv.Itoa(int(payroll.EmployeeID)))

	pdf.Ln(8)

	pdf.Cell(60, 8, "Month")
	pdf.Cell(80, 8, payroll.Month)

	pdf.Ln(8)

	pdf.Cell(60, 8, "Year")
	pdf.Cell(80, 8, strconv.Itoa(payroll.Year))

	pdf.Ln(12)

	pdf.Cell(60, 8, "Basic Salary")
	pdf.Cell(80, 8, strconv.FormatFloat(payroll.BasicSalary, 'f', 2, 64))

	pdf.Ln(8)

	pdf.Cell(60, 8, "Allowance")
	pdf.Cell(80, 8, strconv.FormatFloat(payroll.Allowance, 'f', 2, 64))

	pdf.Ln(8)

	pdf.Cell(60, 8, "Deduction")
	pdf.Cell(80, 8, strconv.FormatFloat(payroll.Deduction, 'f', 2, 64))

	pdf.Ln(8)

	pdf.SetFont("Arial", "B", 12)

	pdf.Cell(60, 8, "Net Salary")
	pdf.Cell(80, 8, strconv.FormatFloat(payroll.NetSalary, 'f', 2, 64))

	pdf.Ln(12)

	pdf.Cell(60, 8, "Status")
	pdf.Cell(80, 8, payroll.Status)

	// =====================================
	// Download
	// =====================================

	c.Header(
		"Content-Type",
		"application/pdf",
	)

	c.Header(
		"Content-Disposition",
		"attachment; filename=Payroll.pdf",
	)

	err = pdf.Output(c.Writer)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

	}
}
