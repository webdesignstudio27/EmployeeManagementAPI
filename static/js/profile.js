const token = localStorage.getItem("token");


fetch("/profile/api", {

    method:"GET",

    headers:{

        "Authorization":"Bearer " + token,

        "Content-Type":"application/json"

    }

})

.then(response=>{


    console.log("Status:",response.status);


    return response.text();


})

.then(data=>{


    console.log("Response:",data);


    const emp = JSON.parse(data);


    document.getElementById("id").value = emp.id;

    document.getElementById("name").innerHTML = emp.name;

    document.getElementById("email").value = emp.email;

    document.getElementById("departmentInput").value = emp.department;

    document.getElementById("salary").value = emp.salary;


})

.catch(error=>{

    console.log(error);

});