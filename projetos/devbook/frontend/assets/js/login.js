$("#login-form").on("submit", loginUser);

function loginUser(event) {
  event.preventDefault();

  $.ajax({
    type: "POST",
    url: "/login",
    data: {
      email: $("#email").val(),
      password: $("#password").val(),
    },
  })
    .done(function () {
      window.location = "/home";
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Usuário ou senha incorretos. Por favor, tente novamente.",
        icon: "error",
      });
    });
}
