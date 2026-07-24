package routes

import (
	"EmployeeManagementAPI/controllers"
	"EmployeeManagementAPI/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	// =====================================
	// Authentication Routes (Public)
	// =====================================

	router.POST(
		"/login",
		controllers.Login,
	)

	// =====================================
	// Profile Route (Logged User)
	// =====================================

	// Profile Page
	// Profile Page
	router.GET("/profile", func(c *gin.Context) {

		c.HTML(
			200,
			"profile.html",
			nil,
		)

	})

	// Profile API
	router.GET(
		"/profile/api",
		middleware.AuthMiddleware(),
		controllers.Profile,
	)

	// =====================================
	// Employee Routes
	// Admin Only
	// =====================================

	employee := router.Group("/employees")

	employee.Use(
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin"),
	)

	{

		employee.GET(
			"",
			controllers.GetEmployees,
		)

		employee.POST(
			"",
			controllers.CreateEmployee,
		)

		employee.GET(
			"/:id",
			controllers.GetEmployeeByID,
		)

		employee.PUT(
			"/:id",
			controllers.UpdateEmployee,
		)

		employee.DELETE(
			"/:id",
			controllers.DeleteEmployee,
		)

	}

	// =====================================
	// Department Routes
	// Admin Only
	// =====================================

	department := router.Group("/departments")

	department.Use(
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin"),
	)

	{

		department.GET(
			"",
			controllers.GetDepartments,
		)

		department.POST(
			"",
			controllers.CreateDepartment,
		)

		department.GET(
			"/:id",
			controllers.GetDepartmentByID,
		)

		department.PUT(
			"/:id",
			controllers.UpdateDepartment,
		)

		department.DELETE(
			"/:id",
			controllers.DeleteDepartment,
		)

	}

	// =====================================
	// Designation Routes
	// Admin Only
	// =====================================

	designation := router.Group("/designations")

	designation.Use(
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin"),
	)

	{

		designation.GET(
			"",
			controllers.GetDesignations,
		)

		designation.POST(
			"",
			controllers.CreateDesignation,
		)

		designation.GET(
			"/:id",
			controllers.GetDesignation,
		)

		designation.PUT(
			"/:id",
			controllers.UpdateDesignation,
		)

		designation.DELETE(
			"/:id",
			controllers.DeleteDesignation,
		)

	}

	// =====================================
	// Attendance Routes
	// Admin + Employee
	// =====================================

	attendance := router.Group("/attendances")

	attendance.Use(
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin", "Employee"),
	)

	{

		attendance.GET(
			"",
			controllers.GetAttendances,
		)

		attendance.POST(
			"",
			controllers.CreateAttendance,
		)

		attendance.GET(
			"/:id",
			controllers.GetAttendanceByID,
		)

		attendance.PUT(
			"/:id",
			controllers.UpdateAttendance,
		)

		attendance.DELETE(
			"/:id",
			controllers.DeleteAttendance,
		)

	}

	// =====================================
	// Leave Routes
	// Admin + Employee
	// =====================================

	leave := router.Group("/leaves")

	leave.Use(
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin", "Employee"),
	)

	{

		leave.GET(
			"",
			controllers.GetLeaves,
		)

		leave.POST(
			"",
			controllers.CreateLeave,
		)

		leave.GET(
			"/:id",
			controllers.GetLeaveByID,
		)

		leave.PUT(
			"/:id",
			controllers.UpdateLeave,
		)

		leave.DELETE(
			"/:id",
			controllers.DeleteLeave,
		)

	}

	// =====================================
	// Payroll Routes
	// Admin + Employee
	// =====================================

	payroll := router.Group("/payrolls")

	payroll.Use(
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin", "Employee"),
	)

	{

		payroll.GET(
			"",
			controllers.GetPayrolls,
		)

		payroll.POST(
			"",
			controllers.CreatePayroll,
		)

		payroll.GET(
			"/:id",
			controllers.GetPayrollByID,
		)

		payroll.PUT(
			"/:id",
			controllers.UpdatePayroll,
		)

		payroll.DELETE(
			"/:id",
			controllers.DeletePayroll,
		)

		payroll.GET(
			"/download/:id",
			controllers.DownloadPayroll,
		)

	}

	// =====================================
	// Dashboard API
	// Admin + Employee
	// =====================================

	router.GET(
		"/dashboard/api",
		middleware.AuthMiddleware(),
		middleware.RoleMiddleware("Admin", "Employee"),
		controllers.GetDashboard,
	)

}
