const API_URL = "/designations";

// ==========================
// JWT Helper
// ==========================

function getAuthHeaders() {

    return {

        "Content-Type": "application/json",

        "Authorization": "Bearer " + localStorage.getItem("token")

    };

}

// ===============================
// Load All Designations
// ===============================
async function loadDesignations() {

    const table = document.getElementById("designationTable");

    if (!table) return;

    try {

        const response = await fetch(API_URL, {

            headers: getAuthHeaders()

        });

        const data = await response.json();

        table.innerHTML = "";

        data.forEach((designation) => {

            table.innerHTML += `
                <tr>
                    <td>${designation.ID}</td>
                    <td>${designation.name}</td>
                    <td>${designation.description}</td>

                    <td>

                        <a href="/designation/edit?id=${designation.ID}"
                           class="btn btn-warning btn-sm">
                            Edit
                        </a>

                        <button
                            class="btn btn-danger btn-sm"
                            onclick="showDeleteModal(${designation.ID})">

                            Delete

                        </button>

                    </td>

                </tr>
            `;

        });

    }

    catch (err) {

        console.log(err);

        alert("Unable to load designations.");

    }

}

// ===============================
// Search
// ===============================
function searchDesignation() {

    let input = document.getElementById("search").value.toLowerCase();

    let rows = document.querySelectorAll("#designationTable tr");

    rows.forEach(row => {

        row.style.display =
            row.innerText.toLowerCase().includes(input)
                ? ""
                : "none";

    });

}

// ===============================
// Save Designation
// ===============================
const createForm = document.getElementById("designationForm");

if (createForm) {

    createForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const designation = {

            name: document.getElementById("name").value,

            description: document.getElementById("description").value

        };

        const response = await fetch(API_URL, {

            method: "POST",

            headers: getAuthHeaders(),

            body: JSON.stringify(designation)

        });

        if (response.ok) {

            alert("Designation Added Successfully");

            window.location.href = "/designation";

        }

        else {

            alert("Unable to Save.");

        }

    });

}

// ===============================
// Load Edit Data
// ===============================
async function loadDesignationById() {

    const form = document.getElementById("designationEditForm");

    if (!form) return;

    const params = new URLSearchParams(window.location.search);

    const id = params.get("id");

    if (!id) return;

    const response = await fetch(API_URL + "/" + id, {

        headers: getAuthHeaders()

    });

    const designation = await response.json();

    document.getElementById("id").value = designation.ID;

    document.getElementById("name").value = designation.name;

    document.getElementById("description").value = designation.description;

}

// ===============================
// Update
// ===============================
const editForm = document.getElementById("designationEditForm");

if (editForm) {

    editForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const id = document.getElementById("id").value;

        const designation = {

            name: document.getElementById("name").value,

            description: document.getElementById("description").value

        };

        const response = await fetch(API_URL + "/" + id, {

            method: "PUT",

            headers: getAuthHeaders(),

            body: JSON.stringify(designation)


        });

        if (response.ok) {

            alert("Designation Updated Successfully");

            window.location.href = "/designation";

        }

        else {

            alert("Update Failed");

        }

    });

}

// ===============================
// Delete Modal
// ===============================
function showDeleteModal(id) {

    document.getElementById("deleteId").value = id;

    let modal = new bootstrap.Modal(document.getElementById("deleteModal"));

    modal.show();

}

// ===============================
// Delete
// ===============================
async function deleteDesignation() {

    const id = document.getElementById("deleteId").value;

    const response = await fetch(API_URL + "/" + id, {

        method: "DELETE",

        headers: getAuthHeaders()

    });

    if (response.ok) {

        let modal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));

        modal.hide();

        loadDesignations();

    }

    else {

        alert("Delete Failed");

    }

}

// ===============================
// Auto Load
// ===============================
document.addEventListener("DOMContentLoaded", function () {

    loadDesignations();

    loadDesignationById();

});