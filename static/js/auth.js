const loginAPI = "/login";

// =====================================
// Login Form Submit
// =====================================

const loginForm = document.getElementById("loginForm");

if (loginForm) {

    loginForm.addEventListener("submit", async function (e) {

        e.preventDefault();

        const username =
            document.getElementById("username").value;

        const password =
            document.getElementById("password").value;

        const loginData = {

            username: username,

            password: password

        };

        try {

            const response = await fetch(loginAPI, {

                method: "POST",

                headers: {

                    "Content-Type": "application/json"

                },

                body: JSON.stringify(loginData)

            });

            const data = await response.json();

            if (response.ok) {

                // Store JWT Token

                localStorage.setItem(
                    "token",
                    data.token
                );

                localStorage.setItem(
                    "role",
                    data.user.role
                );

                // Store Username (Optional)
                localStorage.setItem("username", data.user.username);

                alert("Login Successfully");

                // Redirect based on role
                if (data.user.role === "Admin") {

                    window.location.href = "/dashboard";

                }
                else if (data.user.role === "Employee") {

                    window.location.href = "/attendance";

                }

            }

            else {

                showError(
                    data.error
                );

            }

        }

        catch (error) {

            console.log(error);

            showError(
                "Server error"
            );

        }

    });


}


// =====================================
// Display Error
// =====================================

function showError(message) {


    const errorBox =
        document.getElementById("errorMessage");

    if (errorBox) {

        errorBox.innerHTML = message;

        errorBox.classList.remove(
            "d-none"
        );

    }


}