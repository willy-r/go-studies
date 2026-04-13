$("#register-form").on("submit", registerUser);

function registerUser(event) {
  event.preventDefault();

  if ($("#password").val() !== $("#confirm-password").val()) {
    Swal.fire({
      title: "Erro!",
      text: "As senhas não coincidem. Por favor, tente novamente.",
      icon: "error",
    });
    return;
  }

  $.ajax({
    type: "POST",
    url: "/users",
    data: {
      name: $("#name").val(),
      email: $("#email").val(),
      nick: $("#nick").val(),
      password: $("#password").val(),
    },
  })
    .done(function () {
      Swal.fire({
        title: "Sucesso!",
        text: "Registro realizado com sucesso!",
        icon: "success",
      }).then(function () {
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
              text: "Registro realizado, mas falha ao fazer login automático. Por favor, faça login manualmente.",
              icon: "error",
            }).then(function () {
              window.location = "/login";
            });
          });
      });
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao registrar usuário. Por favor, tente novamente.",
        icon: "error",
      });
    });
}
