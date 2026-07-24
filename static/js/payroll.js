// =====================================
// API URLs
// =====================================

const payrollAPI = "/payrolls";
const employeeAPI = "/employees";
const profileAPI = "/profile/api";

const role = localStorage.getItem("role");

// =====================================
// JWT Header
// =====================================

function getAuthHeaders() {

    return {

        "Content-Type": "application/json",

        "Authorization": "Bearer " + localStorage.getItem("token")

    };

}

// =====================================
// Load Payroll List
// =====================================

async function loadPayrolls() {

    const table = document.getElementById("payrollTable");

    if (!table) return;

    table.innerHTML = "";

    try {

        const response = await fetch(payrollAPI, {

            headers: getAuthHeaders()

        });

        if (!response.ok) {

            console.log(await response.text());

            return;

        }

        // Controller returns []Payroll
        const data = await response.json();

        const payrolls = data.payrolls || [];

        payrolls.forEach(payroll => {

            let action = "";

            // ==========================
            // Admin Buttons
            // ==========================

            if (role === "Admin") {

                action = `

                    <a href="/payroll/edit?id=${payroll.ID}"
                       class="btn btn-warning btn-sm me-1">

                        Edit

                    </a>

                    <button
                        class="btn btn-danger btn-sm"
                        onclick="showDeleteModal(${payroll.ID})">

                        Delete

                    </button>

                `;

            }

            // ==========================
            // Employee Button
            // ==========================

            else {

                action = `

                    <button
                        class="btn btn-primary btn-sm"
                        onclick="downloadPayroll(${payroll.ID})">

                        Download

                    </button>

                `;

            }

            table.innerHTML += `

                <tr>

                    <td>${payroll.ID}</td>

                    <td>${payroll.employee ? payroll.employee.name : "-"}</td>

                    <td>${payroll.basic_salary}</td>

                    <td>${payroll.allowance}</td>

                    <td>${payroll.deduction}</td>

                    <td>${payroll.net_salary}</td>

                    <td>${payroll.month}</td>

                    <td>${payroll.year}</td>

                    <td>

                        <span class="badge ${payroll.status === "Paid" ? "bg-success" : "bg-warning"}">

                            ${payroll.status}

                        </span>

                    </td>

                    <td>

                        ${action}

                    </td>

                </tr>

            `;

        });

    }

    catch (err) {

        console.log(err);

    }

}



// =====================================
// Load Employees Dropdown
// =====================================

async function loadEmployees() {

    const dropdown = document.getElementById("employee");

    if (!dropdown) return;

    try {

        const response = await fetch(employeeAPI, {

            headers: getAuthHeaders()

        });

        if (!response.ok) {

            console.log(await response.text());

            return;

        }

        const data = await response.json();

        const employees = data.employees || [];

        dropdown.innerHTML = "";

        employees.forEach(emp => {

            dropdown.innerHTML += `

                <option value="${emp.id}">

                    ${emp.name}

                </option>

            `;

        });

    }

    catch (err) {

        console.log(err);

    }

}

// =====================================
// Create Payroll
// =====================================

const payrollForm = document.getElementById("payrollForm");

if (payrollForm) {

    payrollForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const payroll = {

            employee_id: Number(
                document.getElementById("employee").value
            ),

            basic_salary: Number(
                document.getElementById("basicSalary").value
            ),

            allowance: Number(
                document.getElementById("allowance").value
            ),

            deduction: Number(
                document.getElementById("deduction").value
            ),

            month:
                document.getElementById("month").value,

            year: Number(
                document.getElementById("year").value
            ),

            status:
                document.getElementById("status").value

        };

        try {

            const response = await fetch(payrollAPI, {

                method: "POST",

                headers: getAuthHeaders(),

                body: JSON.stringify(payroll)

            });

            if (response.ok) {

                alert("Payroll Created Successfully");

                window.location.href = "/payroll";

            }

            else {

                const error = await response.text();

                console.log(error);

                alert(error);

            }

        }

        catch (err) {

            console.log(err);

        }

    });

}



// =====================================
// Load Payroll By ID
// =====================================

async function loadPayrollById() {

    const form = document.getElementById("payrollEditForm");

    if (!form) return;

    const params = new URLSearchParams(window.location.search);

    const id = params.get("id");

    if (!id) return;

    try {

        await loadEmployees();

        const response = await fetch(

            payrollAPI + "/" + id,

            {

                headers: getAuthHeaders()

            }

        );

        if (!response.ok) {

            console.log(await response.text());

            return;

        }

        const payroll = await response.json();

        document.getElementById("id").value = payroll.ID;

        document.getElementById("employee").value = payroll.employee_id;

        document.getElementById("basicSalary").value = payroll.basic_salary;

        document.getElementById("allowance").value = payroll.allowance;

        document.getElementById("deduction").value = payroll.deduction;

        document.getElementById("month").value = payroll.month;

        document.getElementById("year").value = payroll.year;

        document.getElementById("status").value = payroll.status;

    }

    catch (err) {

        console.log(err);

    }

}

// =====================================
// Update Payroll
// =====================================

const payrollEditForm = document.getElementById("payrollEditForm");

if (payrollEditForm) {

    payrollEditForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const id = document.getElementById("id").value;

        const payroll = {

            employee_id: Number(
                document.getElementById("employee").value
            ),

            basic_salary: Number(
                document.getElementById("basicSalary").value
            ),

            allowance: Number(
                document.getElementById("allowance").value
            ),

            deduction: Number(
                document.getElementById("deduction").value
            ),

            month: document.getElementById("month").value,

            year: Number(
                document.getElementById("year").value
            ),

            status: document.getElementById("status").value

        };

        try {

            const response = await fetch(

                payrollAPI + "/" + id,

                {

                    method: "PUT",

                    headers: getAuthHeaders(),

                    body: JSON.stringify(payroll)

                }

            );

            if (response.ok) {

                alert("Payroll Updated Successfully");

                window.location.href = "/payroll";

            }

            else {

                const error = await response.text();

                console.log(error);

                alert(error);

            }

        }

        catch (err) {

            console.log(err);

        }

    });

}


// =====================================
// Search Payroll
// =====================================

function searchPayroll() {

    const input = document
        .getElementById("search")
        .value
        .toLowerCase();

    const rows =
        document.querySelectorAll("#payrollTable tr");

    rows.forEach(row => {

        row.style.display =
            row.innerText
                .toLowerCase()
                .includes(input)
                ? ""
                : "none";

    });

}

// =====================================
// Show Delete Modal
// =====================================

function showDeleteModal(id) {

    document.getElementById("deleteId").value = id;

    const modal = new bootstrap.Modal(
        document.getElementById("deleteModal")
    );

    modal.show();

}

// =====================================
// Delete Payroll
// =====================================

async function deletePayroll() {

    const id =
        document.getElementById("deleteId").value;

    try {

        const response = await fetch(

            payrollAPI + "/" + id,

            {

                method: "DELETE",

                headers: getAuthHeaders()

            }

        );

        if (response.ok) {

            bootstrap.Modal
                .getInstance(
                    document.getElementById("deleteModal")
                )
                .hide();

            alert("Payroll Deleted Successfully");

            loadPayrolls();

        }

        else {

            alert(await response.text());

        }

    }

    catch (err) {

        console.log(err);

    }

}

// =====================================
// Download Payroll
// =====================================

async function downloadPayroll(id) {

    try {

        const response = await fetch("/payrolls/download/" + id, {

            headers: {
                "Authorization": "Bearer " + localStorage.getItem("token")
            }

        });

        if (!response.ok) {

            alert(await response.text());
            return;

        }

        const blob = await response.blob();

        const url = window.URL.createObjectURL(blob);

        const a = document.createElement("a");

        a.href = url;
        a.download = "Payroll.pdf";

        document.body.appendChild(a);

        a.click();

        a.remove();

        window.URL.revokeObjectURL(url);

    } catch (err) {

        console.log(err);

    }

}

// =====================================
// Page Load
// =====================================

document.addEventListener("DOMContentLoaded", function () {

    // Hide Add Payroll button for Employee

    const addBtn =
        document.getElementById("btnAddPayroll");

    if (role === "Employee" && addBtn) {

        addBtn.style.display = "none";

    }

    // Hide Delete Modal for Employee

    if (role === "Employee") {

        const deleteModal =
            document.getElementById("deleteModal");

        if (deleteModal) {

            deleteModal.remove();

        }

    }

    // Load Pages

    loadPayrolls();

    loadEmployees();

    loadPayrollById();

});