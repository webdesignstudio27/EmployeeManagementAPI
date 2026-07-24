const leaveAPI = "/leaves";
const employeeAPI = "/employees";

// ==========================
// JWT Helper
// ==========================
function getAuthHeaders() {
    return {
        "Content-Type": "application/json",
        "Authorization": "Bearer " + localStorage.getItem("token")
    };
}

const role = localStorage.getItem("role");

// =====================================
// Load Leave List
// =====================================
async function loadLeaves() {

    const table = document.getElementById("leaveTable");
    if (!table) return;

    try {

        const response = await fetch(leaveAPI, {
            headers: getAuthHeaders()
        });

        if (!response.ok) {
            alert("Failed to load leaves");
            return;
        }

        const leaves = await response.json();

        table.innerHTML = "";

        leaves.forEach(leave => {

            table.innerHTML += `
            <tr>
                <td>${leave.ID}</td>
                <td>${leave.employee ? leave.employee.name : "-"}</td>
                <td>${leave.leave_type}</td>
                <td>${leave.start_date.substring(0, 10)}</td>
                <td>${leave.end_date.substring(0, 10)}</td>
                <td>
                    <span class="badge ${leave.status === "Approved"
                    ? "bg-success"
                    : leave.status === "Rejected"
                        ? "bg-danger"
                        : "bg-warning"
                }">
                        ${leave.status}
                    </span>
                </td>
                <td>
                    ${role === "Admin" ? `
                        <a href="/leave/edit?id=${leave.ID}"
                            class="btn btn-warning btn-sm">
                             Edit
                        </a>
                    ` : ""}

                    <button class="btn btn-danger btn-sm" onclick="showDeleteModal(${leave.ID})">
                         Delete
                    </button>
                </td>
            </tr>
            `;
        });

    } catch (err) {
        console.log(err);
    }
}

// =====================================
// Load Employees (Admin Only)
// =====================================
async function loadEmployees() {

    if (role !== "Admin")
        return;

    const dropdown = document.getElementById("employee");

    if (!dropdown)
        return;

    try {

        const response = await fetch(employeeAPI, {
            headers: getAuthHeaders()
        });

        const data = await response.json();

        dropdown.innerHTML = "";

        data.employees.forEach(emp => {

            dropdown.innerHTML += `
                <option value="${emp.id}">
                    ${emp.name}
                </option>
            `;

        });

    } catch (err) {

        console.log(err);

    }
}

// =====================================
// Load Logged-in Employee
// =====================================

async function loadEmployeeProfile() {

    if (role !== "Employee")
        return;

    try {

        const response = await fetch("/profile/api", {

            method: "GET",

            headers: getAuthHeaders()

        });

        if (!response.ok) {

            console.log("Failed to load profile");

            return;

        }

        const emp = await response.json();

        const employeeId = document.getElementById("employee");
        const employeeName = document.getElementById("employeeName");

        if (employeeId)
            employeeId.value = emp.id;

        if (employeeName)
            employeeName.value = emp.name;

        const status = document.getElementById("status");

        if (status)
            status.value = "Pending";

    }

    catch (err) {

        console.log(err);

    }

}
// =====================================
// Create Leave
// =====================================

const leaveForm = document.getElementById("leaveForm");

if (leaveForm) {

    if (role !== "Admin") {

        const empGroup = document.getElementById("employeeGroup");

        if (empGroup)
            empGroup.style.display = "none";

    }

    leaveForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const leave = {

            employee_id:
                role === "Admin"
                    ? Number(document.getElementById("employee").value)
                    : 0,

            leave_type: document.getElementById("leaveType").value,

            start_date:
                document.getElementById("startDate").value + "T00:00:00Z",

            end_date:
                document.getElementById("endDate").value + "T00:00:00Z",

            reason: document.getElementById("reason").value,

            status: document.getElementById("status").value

        };

        try {

            const response = await fetch(leaveAPI, {

                method: "POST",

                headers: getAuthHeaders(),

                body: JSON.stringify(leave)

            });

            if (response.ok) {

                alert("Leave Applied Successfully");

                window.location = "/leave";

            } else {

                alert(await response.text());

            }

        } catch (err) {

            console.log(err);

        }

    });

}

// =====================================
// Load Leave By ID
// =====================================

async function loadLeaveById() {

    const form = document.getElementById("leaveEditForm");

    if (!form)
        return;

    const params = new URLSearchParams(window.location.search);

    const id = params.get("id");

    if (!id)
        return;

    await loadEmployees();

    try {

        const response = await fetch(leaveAPI + "/" + id, {

            headers: getAuthHeaders()

        });

        const leave = await response.json();

        document.getElementById("id").value = leave.ID;

        if (role === "Admin") {
            document.getElementById("employee").value = leave.employee_id;
        }

        document.getElementById("leaveType").value = leave.leave_type;

        document.getElementById("startDate").value =
            leave.start_date.substring(0, 10);

        document.getElementById("endDate").value =
            leave.end_date.substring(0, 10);

        document.getElementById("reason").value = leave.reason;

        document.getElementById("status").value = leave.status;

    } catch (err) {

        console.log(err);

    }

}

// =====================================
// Update Leave
// =====================================

const leaveEditForm = document.getElementById("leaveEditForm");

if (leaveEditForm) {

    leaveEditForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const id = document.getElementById("id").value;

        const leave = {

           employee_id: Number(document.getElementById("employee").value),

            leave_type: document.getElementById("leaveType").value,

            start_date:
                document.getElementById("startDate").value + "T00:00:00Z",

            end_date:
                document.getElementById("endDate").value + "T00:00:00Z",

            reason: document.getElementById("reason").value,

            status: document.getElementById("status").value

        };

        try {

            const response = await fetch(leaveAPI + "/" + id, {

                method: "PUT",

                headers: getAuthHeaders(),

                body: JSON.stringify(leave)

            });

            if (response.ok) {

                alert("Leave Updated Successfully");

                window.location = "/leave";

            } else {

                alert(await response.text());

            }

        } catch (err) {

            console.log(err);

        }

    });

}

// =====================================
// Search
// =====================================

function searchLeave() {

    const input = document.getElementById("search").value.toLowerCase();

    const rows = document.querySelectorAll("#leaveTable tr");

    rows.forEach(row => {

        row.style.display =
            row.innerText.toLowerCase().includes(input)
                ? ""
                : "none";

    });

}

// =====================================
// Delete
// =====================================

function showDeleteModal(id) {

    document.getElementById("deleteId").value = id;

    new bootstrap.Modal(document.getElementById("deleteModal")).show();

}

async function deleteLeave() {

    const id = document.getElementById("deleteId").value;

    const response = await fetch(leaveAPI + "/" + id, {

        method: "DELETE",

        headers: getAuthHeaders()

    });

    if (response.ok) {

        bootstrap.Modal.getInstance(
            document.getElementById("deleteModal")
        ).hide();

        alert("Leave Deleted Successfully");

        loadLeaves();

    } else {

        alert(await response.text());

    }

}

// =====================================
// Page Load
// =====================================

document.addEventListener("DOMContentLoaded", () => {

    if (role === "Admin") {

        const btn = document.getElementById("btnApplyLeave");

        if (btn)
            btn.style.display = "none";
    }

    loadLeaves();

    loadEmployees();

    loadEmployeeProfile();

    loadLeaveById();

});