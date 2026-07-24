// =====================================
// Common JWT API Helper
// =====================================


function getToken(){


    return localStorage.getItem("token");


}




async function apiRequest(url, options = {}){


    const token = getToken();



    options.headers = {


        "Content-Type":"application/json",


        "Authorization":"Bearer " + token,


        ...options.headers


    };



    return await fetch(
        url,
        options
    );


}