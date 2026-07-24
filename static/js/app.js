console.log("NEW APP.JS LOADED - JULY 21");
const API = "/employees";
const departmentAPI = "/departments";
const designationAPI = "/designations";

function getAuthHeaders() {

    return {

        "Content-Type": "application/json",

        "Authorization":
            "Bearer " + localStorage.getItem("token")

    };

}

// ==============================
// Page Load
// ==============================

document.addEventListener("DOMContentLoaded", async () => {

    // Employee List Page
    if (document.getElementById("employeeTable")) {
        loadEmployees();
    }

    // Create Employee Page
    if (document.getElementById("employeeForm")) {

        await loadDepartments();

        await loadDesignations();

    }

    // Edit Employee Page
    if (document.getElementById("id")) {

        await loadDepartments();

        await loadDesignations();

        const params = new URLSearchParams(window.location.search);

        if (params.has("id")) {

            loadEmployeeForEdit();

        }
    }

});

// ==============================
// Load Employees
// ==============================

function loadEmployees() {

    console.log("Loading employees...");

    fetch(API, {

        headers: getAuthHeaders()

    })

        .then(response => {

            if (!response.ok) {

                throw new Error("HTTP Status: " + response.status);

            }

            return response.json();

        })

        .then(data => {

            let rows = "";

            data.employees.forEach(emp => {

                rows += `

            <tr>

                <td>${emp.id}</td>

                <td>${emp.name}</td>

                <td>${emp.email}</td>

                <td>${emp.department ? emp.department.departmentName : "-"}</td>

                <td>${emp.designation ? emp.designation.name : "-"}</td>

                <td>₹ ${emp.salary}</td>

                <td>

                    <a href="/edit?id=${emp.id}"
                       class="btn btn-warning btn-sm">

                        Edit

                    </a>

                    <button
                        class="btn btn-danger btn-sm"
                        onclick="deleteEmployee(${emp.id})">

                        Delete

                    </button>

                </td>

            </tr>

            `;

            });

            document.getElementById("employeeTable").innerHTML = rows;

        })

        .catch(error => {

            console.log(error);

        });

}



// ==============================
// Load Departments
// ==============================

async function loadDepartments() {

    const select = document.getElementById("department");

    if (!select) return;


    try {

        const response = await fetch(departmentAPI, {

            headers: getAuthHeaders()

        });


        if (!response.ok) {

            throw new Error(
                "Unable to load departments"
            );

        }


        const data = await response.json();


        console.log("Department Data:", data);


        select.innerHTML = `
            <option value="">
                Select Department
            </option>
        `;


        data.departments.forEach(dep => {

            select.innerHTML += `

        <option value="${String(dep.ID || dep.id)}">

            ${dep.departmentName || dep.name}

        </option>

    `;

        });


    }

    catch (err) {

        console.log("Department Error:", err);

    }

}
// ==============================
// Load Designations
// ==============================
// ==============================
// Load Designations
// ==============================

async function loadDesignations() {

    const select = document.getElementById("designation");

    if (!select) return;


    try {

        const response = await fetch(designationAPI, {

            headers: getAuthHeaders()

        });


        if (!response.ok) {

            throw new Error(
                "Unable to load designations"
            );

        }


        const data = await response.json();


        console.log("Designation Data:", data);


        select.innerHTML = `
            <option value="">
                Select Designation
            </option>
        `;


        data.forEach(designation => {

            select.innerHTML += `

        <option value="${String(designation.ID || designation.id)}">

            ${designation.name}

        </option>

    `;

        });


    }

    catch (err) {

        console.log("Designation Error:", err);

    }

}

// ==============================
// Search Employee
// ==============================

function searchEmployee() {

    const input = document
        .getElementById("search")
        .value
        .toLowerCase();

    const rows = document.querySelectorAll("#employeeTable tr");

    rows.forEach(row => {

        const text = row.innerText.toLowerCase();

        row.style.display = text.includes(input)
            ? ""
            : "none";

    });

}

// ==============================
// Create Employee
// ==============================

function createEmployee() {

    const name = document.getElementById("name").value.trim();

    const email = document.getElementById("email").value.trim();

    const departmentID = Number(
        document.getElementById("department").value
    );

    const designationID = Number(
        document.getElementById("designation").value
    );

    const salary = Number(
        document.getElementById("salary").value
    );

    // ==========================
    // Name Validation
    // ==========================

    if (name === "") {

        alert("Please enter employee name");

        return;

    }

    if (name.length < 3) {

        alert("Name must contain minimum 3 characters");

        return;

    }

    // ==========================
    // Email Validation
    // ==========================

    const emailPattern =
        /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

    if (!emailPattern.test(email)) {

        alert("Please enter valid email");

        return;

    }

    // ==========================
    // Department Validation
    // ==========================

    if (departmentID === 0 || isNaN(departmentID)) {

        alert("Please select Department");

        return;

    }

    // ==========================
    // Designation Validation
    // ==========================

    if (designationID === 0 || isNaN(designationID)) {

        alert("Please select Designation");

        return;

    }

    // ==========================
    // Salary Validation
    // ==========================

    if (salary <= 0) {

        alert("Salary must be greater than zero");

        return;

    }

    // ==========================
    // JSON Object
    // ==========================

    const employee = {

        name: name,

        email: email,

        department_id: departmentID,

        designation_id: designationID,

        salary: salary

    };

    fetch(API, {

        method: "POST",

        headers: getAuthHeaders(),

        body: JSON.stringify(employee)

    })

        .then(async response => {

            if (!response.ok) {

                const error = await response.text();

                throw new Error(error);

            }

            return response.json();

        })

        .then(() => {

            alert("Employee Added Successfully");

            window.location.href = "/employee";

        })

        .catch(error => {

            console.log(error);

            alert(error.message);

        });

}

// ==============================
// Clear Form
// ==============================

function clearForm() {

    if (document.getElementById("name"))
        document.getElementById("name").value = "";

    if (document.getElementById("email"))
        document.getElementById("email").value = "";

    if (document.getElementById("department"))
        document.getElementById("department").value = "";

    if (document.getElementById("salary"))
        document.getElementById("salary").value = "";

}

// ==============================
// Load Employee For Edit Page
// ==============================

async function loadEmployeeForEdit() {

    const params = new URLSearchParams(window.location.search);

    const id = params.get("id");


    if (!id) {
        alert("Employee ID missing");
        return;
    }


    try {


        // First load dropdown options

        await loadDepartments();

        await loadDesignations();



        // Then load employee

        const response = await fetch(API + "/" + id, {

            headers: getAuthHeaders()

        });


        const emp = await response.json();


        console.log("EDIT EMPLOYEE RESPONSE:", emp);



        document.getElementById("id").value = emp.ID || emp.id;

        document.getElementById("name").value = emp.name;

        document.getElementById("email").value = emp.email;

        document.getElementById("salary").value = emp.salary;



        // Department ID

        let departmentId =
            emp.department_id ||
            emp.DepartmentID ||
            emp.department?.ID ||
            emp.department?.id;



        // Designation ID

        let designationId =
            emp.designation_id ||
            emp.DesignationID ||
            emp.designation?.ID ||
            emp.designation?.id;



        console.log("Department ID:", departmentId);

        console.log("Designation ID:", designationId);



        document.getElementById("department").value = String(departmentId);


        document.getElementById("designation").value = String(designationId);

        console.log(
            "Selected Department:",
            document.getElementById("department").value
        );


        console.log(
            "Selected Designation:",
            document.getElementById("designation").value
        );



    }

    catch (error) {

        console.log(error);

        alert("Employee loading failed");

    }

}
// ==============================
// Update Employee
// ==============================

function updateEmployee() {


    const id = document.getElementById("id").value;


    const departmentID =
        Number(document.getElementById("department").value);


    const designationID =
        Number(document.getElementById("designation").value);



    const employee = {


        name: document.getElementById("name").value.trim(),


        email: document.getElementById("email").value.trim(),


        department_id: departmentID,


        designation_id: designationID,


        salary: Number(
            document.getElementById("salary").value
        )


    };


    console.log("Updating Employee:", employee);



    fetch(API + "/" + id, {


        method: "PUT",


        headers: getAuthHeaders(),


        body: JSON.stringify(employee)


    })


        .then(async response => {


            if (!response.ok) {


                const error = await response.text();

                throw new Error(error);


            }


            return response.json();


        })


        .then(data => {


            console.log("Updated:", data);


            alert("Employee Updated Successfully");


            window.location.href = "/employee";


        })


        .catch(error => {


            console.log(error);


            alert("Update Failed");


        });


}

// ==============================
// Delete Employee
// ==============================

function deleteEmployee(id) {

    if (!confirm("Are you sure you want to delete this employee?")) {
        return;
    }

    fetch(API + "/" + id, {

        method: "DELETE",

        headers: getAuthHeaders()

    })

        .then(response => {

            if (!response.ok) {
                throw new Error("Unable to delete employee.");
            }

            return response.json();

        })

        .then(data => {

            alert(data.message || "Employee deleted successfully.");

            loadEmployees();

        })

        .catch(error => {

            console.error(error);

            alert("Delete failed.");

        });

}

// ==============================
// Clear Form
// ==============================

function clearForm() {

    if (document.getElementById("name"))
        document.getElementById("name").value = "";

    if (document.getElementById("email"))
        document.getElementById("email").value = "";

    if (document.getElementById("department"))
        document.getElementById("department").selectedIndex = 0;

    if (document.getElementById("designation"))
        document.getElementById("designation").selectedIndex = 0;

    if (document.getElementById("salary"))
        document.getElementById("salary").value = "";

}


// ==============================
// Reset Form (Optional)
// ==============================
// ==============================
// Reset Form
// ==============================

function resetForm() {

    if (document.getElementById("id"))
        document.getElementById("id").value = "";

    if (document.getElementById("name"))
        document.getElementById("name").value = "";

    if (document.getElementById("email"))
        document.getElementById("email").value = "";

    if (document.getElementById("department"))
        document.getElementById("department").selectedIndex = 0;

    if (document.getElementById("designation"))
        document.getElementById("designation").selectedIndex = 0;

    if (document.getElementById("salary"))
        document.getElementById("salary").value = "";

}


// ==============================
// Logout (Optional)
// ==============================

function logout() {

    if (confirm("Do you want to logout?")) {


        localStorage.removeItem("token");

        localStorage.removeItem("role");


        window.location.href = "/login";


    }

}