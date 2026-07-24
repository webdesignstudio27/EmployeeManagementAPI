const attendanceAPI = "/attendances";
const employeeAPI = "/employees";
const profileAPI = "/profile/api";

const role = localStorage.getItem("role");

function getAuthHeaders() {

    return {

        "Content-Type": "application/json",

        "Authorization":
            "Bearer " + localStorage.getItem("token")

    };

}

// ==========================
// Load Attendance List
// ==========================
async function loadAttendances() {

    const table = document.getElementById("attendanceTable");

    if (!table) return;

    try {

        const response = await fetch(attendanceAPI, {
            headers: getAuthHeaders()
        });

        const data = await response.json();

        const attendances = Array.isArray(data)
            ? data
            : data.attendances;

        table.innerHTML = "";

        attendances.forEach(attendance => {

            let action = "";

            if (role === "Admin") {

                action = `
                    <a href="/attendance/edit?id=${attendance.ID}"
                        class="btn btn-warning btn-sm">
                        Edit
                    </a>
                `;

            }

            if (role === "Employee") {

                action = `
                    <button
                        class="btn btn-danger btn-sm"
                        onclick="showDeleteModal(${attendance.ID})">
                        Delete
                    </button>
                `;

            }

            table.innerHTML += `
            <tr>
                <td>${attendance.ID}</td>
                <td>${attendance.employee ? attendance.employee.name : "-"}</td>
                <td>${attendance.attendance_date.substring(0,10)}</td>
                <td>${attendance.check_in}</td>
                <td>${attendance.check_out}</td>
                <td>${attendance.status}</td>
                <td>${action}</td>
            </tr>
            `;

        });

    } catch (err) {

        console.log(err);

    }

}

// ==========================
// Load Employees Dropdown
// ==========================
async function loadEmployees() {

    const dropdown = document.getElementById("employee");

    if (!dropdown) return;

    dropdown.innerHTML = "";

    if (role === "Admin") {

        try {

            const response = await fetch(employeeAPI, {
                headers: getAuthHeaders()
            });

            if (!response.ok) {
                alert("Failed to load employees");
                return;
            }

            const data = await response.json();

            // Handle both API formats
            const employees = Array.isArray(data)
                ? data
                : (data.employees || []);

            employees.forEach(emp => {

                dropdown.innerHTML += `
                    <option value="${emp.id}">
                        ${emp.name}
                    </option>
                `;

            });

        } catch (err) {

            console.error(err);

        }

    } else {

        try {

            const response = await fetch(profileAPI, {
                headers: getAuthHeaders()
            });

            if (!response.ok) {
                alert("Failed to load profile");
                return;
            }

            const emp = await response.json();

            dropdown.innerHTML = `
                <option value="${emp.id}">
                    ${emp.name}
                </option>
            `;

        } catch (err) {

            console.error(err);

        }

    }

}

// ==========================
// Create Attendance
// ==========================
const attendanceForm = document.getElementById("attendanceForm");

if (attendanceForm) {

    attendanceForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const attendance = {

            employee_id: document.getElementById("employee")
                ? Number(document.getElementById("employee").value)
                : 0,

            attendance_date: document.getElementById("attendanceDate").value + "T00:00:00Z",

            check_in: document.getElementById("checkIn").value,

            check_out: document.getElementById("checkOut").value,

            status: role === "Employee"
                ? "Present"
                : document.getElementById("status").value

        };

        const response = await fetch(attendanceAPI, {

            method: "POST",

            headers: getAuthHeaders(),

            body: JSON.stringify(attendance)

        });

        if (response.ok) {

            alert("Attendance Added Successfully");

            window.location = "/attendance";

        } else {

            const error = await response.text();

            alert(error);

        }

    });

}

// ==========================
// Load Attendance By ID
// ==========================
async function loadAttendanceById() {

    await loadEmployees();

    const form = document.getElementById("attendanceEditForm");

    if (!form) return;

    const params = new URLSearchParams(window.location.search);

    const id = params.get("id");

    if (!id) return;

    await loadEmployees();

    const response = await fetch(attendanceAPI + "/" + id, {

        headers: getAuthHeaders()

    });

    const attendance = await response.json();

    document.getElementById("id").value = attendance.ID;

    if (role === "Admin") {

        document.getElementById("employee").value = attendance.employee_id.toString();

    }

    document.getElementById("attendanceDate").value =
        attendance.attendance_date.substring(0, 10);

    document.getElementById("checkIn").value = attendance.check_in;

    document.getElementById("checkOut").value = attendance.check_out;

    document.getElementById("status").value = attendance.status;

}

// ==========================
// Update Attendance
// ==========================
const attendanceEditForm = document.getElementById("attendanceEditForm");

if (attendanceEditForm) {

    attendanceEditForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const id = document.getElementById("id").value;

        const attendance = {

            employee_id: document.getElementById("employee")
                ? Number(document.getElementById("employee").value)
                : 0,

            attendance_date: document.getElementById("attendanceDate").value + "T00:00:00Z",

            check_in: document.getElementById("checkIn").value,

            check_out: document.getElementById("checkOut").value,

            status: document.getElementById("status").value

        };

        const response = await fetch(attendanceAPI + "/" + id, {

            method: "PUT",

            headers: getAuthHeaders(),

            body: JSON.stringify(attendance)

        });

        if (response.ok) {

            alert("Attendance Updated Successfully");

            window.location = "/attendance";

        } else {

            const error = await response.text();

            alert(error);

        }

    });

}

// ==========================
// Search Attendance
// ==========================
function searchAttendance() {

    let input = document.getElementById("search").value.toLowerCase();

    let rows = document.querySelectorAll("#attendanceTable tr");

    rows.forEach(row => {

        row.style.display = row.innerText.toLowerCase().includes(input)
            ? ""
            : "none";

    });

}

// ==========================
// Delete Modal
// ==========================
function showDeleteModal(id) {

    document.getElementById("deleteId").value = id;

    let modal = new bootstrap.Modal(document.getElementById("deleteModal"));

    modal.show();

}

// ==========================
// Delete Attendance
// ==========================
async function deleteAttendance() {

    const id = document.getElementById("deleteId").value;

    const response = await fetch(attendanceAPI + "/" + id, {

        method: "DELETE",

        headers: getAuthHeaders()

    });

    if (response.ok) {

        let modal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));

        modal.hide();

        loadAttendances();

    } else {

        alert("Delete Failed");

    }

}

// ==========================
// Page Load
// ==========================
document.addEventListener("DOMContentLoaded", function () {

    loadAttendances();

    loadEmployees();

    loadAttendanceById();

    // Hide Add Attendance button for Employee
    // Hide Add Attendance button for Admin
    const addBtn = document.querySelector('a[href="/attendance/create"]');

    if (role === "Admin" && addBtn) {

        addBtn.style.display = "none";

    }

    // Employee Create page
    if (role === "Employee") {

        const employeeGroup = document.getElementById("employeeGroup");

        if (employeeGroup) {

            employeeGroup.style.display = "none";

        }

    }

    // Employee cannot change status
    if (role === "Employee") {

        const status = document.getElementById("status");

        if (status) {

            status.value = "Present";
            status.disabled = true;

        }

    }

});