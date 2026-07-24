const DEPARTMENT_API = "/departments";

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

document.addEventListener("DOMContentLoaded", function () {


    // Department List Page

    if (document.getElementById("departmentTable")) {

        loadDepartments();

    }



    // Department Edit Page

    if (document.getElementById("departmentId")) {


        const params = new URLSearchParams(window.location.search);


        if (params.has("id")) {

            loadDepartmentForEdit();

        }

    }


});




// ==============================
// Load Departments
// ==============================


function loadDepartments() {


    fetch(DEPARTMENT_API, {

        headers: getAuthHeaders()

    })


        .then(response => {


            if (!response.ok) {

                throw new Error("Unable to fetch departments");

            }


            return response.json();


        })


        .then(data => {


            let rows = "";


            if (!data.departments || data.departments.length === 0) {


                rows = `

            <tr>

                <td colspan="4" class="text-danger text-center">

                    No Departments Found

                </td>

            </tr>

            `;


            }

            else {


                data.departments.forEach(dep => {


                    rows += `

                <tr>

                    <td>${dep.id}</td>

                    <td>${dep.departmentName}</td>

                    <td>${dep.description}</td>


                    <td>


                        <a 
                        href="/department/edit?id=${dep.id}"
                        class="btn btn-warning btn-sm">

                            Edit

                        </a>



                        <button

                        class="btn btn-danger btn-sm ms-1"

                        onclick="deleteDepartment(${dep.id})">

                            Delete

                        </button>


                    </td>


                </tr>


                `;


                });


            }



            document.getElementById("departmentTable").innerHTML = rows;


        })


        .catch(error => {


            console.error(error);


            document.getElementById("departmentTable").innerHTML = `

        <tr>

            <td colspan="4" class="text-danger text-center">

                Failed to load departments

            </td>

        </tr>

        `;


        });


}






// ==============================
// Search Department
// ==============================


function searchDepartment() {


    let input = document

        .getElementById("search")

        .value

        .toLowerCase();



    let rows = document.querySelectorAll("#departmentTable tr");



    rows.forEach(row => {


        let text = row.innerText.toLowerCase();



        row.style.display = text.includes(input)
            ?
            ""
            :
            "none";


    });


}







// ==============================
// Create Department
// ==============================


function createDepartment() {


    let departmentName = document

        .getElementById("departmentName")

        .value

        .trim();



    let description = document

        .getElementById("description")

        .value

        .trim();




    // Validation


    if (departmentName === "") {

        alert("Enter Department Name");

        return;

    }



    if (description === "") {

        alert("Enter Description");

        return;

    }




    let department = {


        departmentName: departmentName,


        description: description


    };




    fetch(DEPARTMENT_API, {

        method: "POST",

        headers: getAuthHeaders(),

        body: JSON.stringify(department)

    })


        .then(response => {


            if (!response.ok) {

                throw new Error("Department creation failed");

            }


            return response.json();


        })


        .then(data => {


            alert("Department Created Successfully");


            window.location.href = "/department";


        })


        .catch(error => {


            console.error(error);


            alert("Unable to create department");


        });



}









// ==============================
// Load Department For Edit
// ==============================

function loadDepartmentForEdit() {

    const params = new URLSearchParams(window.location.search);


    const id = params.get("id");


    console.log("Department ID:", id);


    if (!id) {
        alert("Department ID not found");
        return;
    }



    fetch(DEPARTMENT_API + "/" + id, {

        headers: getAuthHeaders()

    })


        .then(response => {


            console.log("Response Status:", response.status);


            if (!response.ok) {
                throw new Error("Department not found");
            }


            return response.json();


        })


        .then(dep => {


            console.log("Department Data:", dep);



            document.getElementById("departmentId").value = dep.id;


            document.getElementById("departmentName").value = dep.departmentName;


            document.getElementById("description").value = dep.description;



        })


        .catch(error => {


            console.error(error);


            alert("Unable to load department");


        });


}






// ==============================
// Update Department
// ==============================


function updateDepartment() {


    let id = document

        .getElementById("departmentId")

        .value;




    let departmentName = document

        .getElementById("departmentName")

        .value

        .trim();




    let description = document

        .getElementById("description")

        .value

        .trim();





    if (departmentName === "") {

        alert("Enter Department Name");

        return;

    }






    let department = {


        departmentName: departmentName,


        description: description


    };





    fetch(DEPARTMENT_API + "/" + id, {

        method: "PUT",

        headers: getAuthHeaders(),

        body: JSON.stringify(department)


    })



        .then(response => {


            if (!response.ok) {

                throw new Error("Update failed");

            }


            return response.json();


        })



        .then(data => {


            alert("Department Updated Successfully");


            window.location.href = "/department";


        })



        .catch(error => {


            console.error(error);


            alert("Unable to update department");


        });



}









// ==============================
// Delete Department
// ==============================


function deleteDepartment(id) {


    if (!confirm("Delete this department?")) {

        return;

    }





    fetch(DEPARTMENT_API + "/" + id, {


        method: "DELETE",

        headers: getAuthHeaders()


    })



        .then(response => {


            if (!response.ok) {

                throw new Error("Delete failed");

            }


            return response.json();


        })



        .then(data => {


            alert("Department Deleted Successfully");


            loadDepartments();


        })



        .catch(error => {


            console.error(error);


            alert("Unable to delete department");


        });



}