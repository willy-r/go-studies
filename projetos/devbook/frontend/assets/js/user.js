$("#unfollow").on("click", unfollow);
$("#follow").on("click", follow);
$("#edit-user").on("submit", edit);
$("#update-password").on("submit", updatePassword);
$("#delete-user").on("click", deleteUser);

function unfollow(event) {
  event.preventDefault();

  const clickedElement = $(event.target);
  const userId = clickedElement.data("user-id");

  clickedElement.prop("disabled", true);
  $.ajax({
    type: "POST",
    url: `/users/${userId}/unfollow`,
  })
    .done(function () {
      window.location = `/users/${userId}`;
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao parar de seguir usuário. Por favor, tente novamente.",
        icon: "error",
      });
      clickedElement.prop("disabled", false);
    });
}

function follow(event) {
  event.preventDefault();

  const clickedElement = $(event.target);
  const userId = clickedElement.data("user-id");

  clickedElement.prop("disabled", true);
  $.ajax({
    type: "POST",
    url: `/users/${userId}/follow`,
  })
    .done(function () {
      window.location = `/users/${userId}`;
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao seguir usuário. Por favor, tente novamente.",
        icon: "error",
      });
      clickedElement.prop("disabled", false);
    });
}

function edit(event) {
  event.preventDefault();

  $.ajax({
    type: "PUT",
    url: "/edit-profile",
    data: {
      name: $("#name").val(),
      email: $("#email").val(),
      nick: $("#nick").val(),
    },
  })
    .done(function () {
      Swal.fire({
        title: "Sucesso!",
        text: "Perfil atualizado com sucesso!",
        icon: "success",
      }).then(function () {
        window.location = "/profile";
      });
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao atualizar perfil. Por favor, tente novamente.",
        icon: "error",
      });
    });
}

function updatePassword(event) {
  event.preventDefault();

  if ($("#new-password").val() !== $("#new-password-confirm").val()) {
    Swal.fire({
      title: "Erro!",
      text: "As senhas não coincidem. Por favor, tente novamente.",
      icon: "error",
    });
    return;
  }

  $.ajax({
    type: "POST",
    url: "/update-password",
    data: {
      current_password: $("#current-password").val(),
      new_password: $("#new-password").val(),
    },
  })
    .done(function () {
      Swal.fire({
        title: "Sucesso!",
        text: "Senha atualizada com sucesso!",
        icon: "success",
      }).then(function () {
        window.location = "/profile";
      });
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao atualizar senha. Por favor, tente novamente.",
        icon: "error",
      });
    });
}

function deleteUser(event) {
  event.preventDefault();

  Swal.fire({
    title: "Tem certeza?",
    text: "Esta ação é irreversível. Sua conta e todos os seus dados serão permanentemente excluídos.",
    icon: "warning",
    showCancelButton: true,
    confirmButtonText: "Sim, excluir minha conta",
    confirmButtonColor: "#d33",
    cancelButtonText: "Cancelar",
    cancelButtonColor: "#3085d6",
  }).then((result) => {
    if (!result.value) return;
    performDeleteUser();
  });
}

function performDeleteUser() {
  $.ajax({
    type: "DELETE",
    url: `/delete-user`,
  })
    .done(function () {
      Swal.fire({
        title: "Conta Excluída",
        text: "Sua conta foi excluída com sucesso. Sentiremos sua falta!",
        icon: "success",
      }).then(function () {
        window.location = "/logout";
      });
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao excluir o seu usuário. Por favor, tente novamente.",
        icon: "error",
      });
    });
}
