const dashboardAPI = "/dashboard/api";


// =====================================
// Load Dashboard Data
// =====================================

async function loadDashboard(){


    try{


        const response = await apiRequest(dashboardAPI);


        const data = await response.json();



        // Cards


        document.getElementById("employeeCount").innerHTML =
            data.total_employees;



        document.getElementById("departmentCount").innerHTML =
            data.total_departments;



        document.getElementById("designationCount").innerHTML =
            data.total_designations;



        document.getElementById("attendanceCount").innerHTML =
            data.total_attendances;



        document.getElementById("leaveCount").innerHTML =
            data.total_leaves;



        document.getElementById("payrollCount").innerHTML =
            data.total_payrolls;




        createCharts(data);



    }


    catch(error){


        console.log(error);


    }


}







// =====================================
// Create Charts
// =====================================


function createCharts(data){



    // Employee Chart


    const employeeChart =
    document.getElementById("employeeChart");



    new Chart(employeeChart, {


        type:"bar",


        data:{


            labels:[

                "Employees",

                "Departments",

                "Designations"

            ],


            datasets:[{


                label:"Count",


                data:[

                    data.total_employees,

                    data.total_departments,

                    data.total_designations

                ]


            }]

        }


    });







    // System Chart


    const systemChart =
    document.getElementById("systemChart");




    new Chart(systemChart,{


        type:"doughnut",


        data:{


            labels:[


                "Attendance",

                "Leaves",

                "Payroll"


            ],


            datasets:[{


                label:"Records",


                data:[


                    data.total_attendances,

                    data.total_leaves,

                    data.total_payrolls


                ]


            }]


        }



    });



}







// =====================================
// Page Load
// =====================================


document.addEventListener(
"DOMContentLoaded",
function(){


    loadDashboard();


});