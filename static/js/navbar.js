console.log("NEW Navbar JS Loaded");
document.addEventListener("DOMContentLoaded", function () {

    const role = localStorage.getItem("role");

    console.log("Role:", role);

    // Hide all menu items first
    hide("navDashboard");
    hide("navEmployee");
    hide("navDepartment");
    hide("navDesignation");
    hide("navAttendance");
    hide("navLeave");
    hide("navPayroll");
    hide("navProfile");

    if (role === "Admin") {
        // Admin menus
        show("navDashboard");
        show("navEmployee");
        show("navDepartment");
        show("navDesignation");
        show("navAttendance");
        show("navLeave");
        show("navPayroll");
        // Profile is hidden
    }
    else if (role === "Employee") {
        // Employee only
        show("navAttendance");
        show("navLeave");
        show("navPayroll");
        show("navProfile");
    }

});

function hide(id) {
    const element = document.getElementById(id);
    if (element) {
        element.style.display = "none";
    }
}

function show(id) {
    const element = document.getElementById(id);
    if (element) {
        element.style.display = "";
    }
}

function logout() {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    window.location.href = "/";
}