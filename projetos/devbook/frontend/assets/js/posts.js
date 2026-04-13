$("#post-form").on("submit", createPost);
$(document).on("click", ".like-post", likePost);
$(document).on("click", ".dislike-post", dislikePost);
$("#edit-post").on("click", updatePost);
$(".delete-post").on("click", deletePost);

function createPost(event) {
  event.preventDefault();

  $.ajax({
    type: "POST",
    url: "/posts",
    data: {
      title: $("#title").val(),
      content: $("#content").val(),
    },
  })
    .done(function () {
      window.location = "/home";
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao criar a publicação. Por favor, tente novamente.",
        icon: "error",
      });
    });
}

function likePost(event) {
  event.preventDefault();

  const clickedElement = $(event.target);
  const postId = getPostIdFromElement(clickedElement);

  clickedElement.prop("disabled", true);
  $.ajax({
    type: "POST",
    url: `/posts/${postId}/like`,
  })
    .done(function () {
      incrementLikeCount(clickedElement);
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao curtir a publicação. Por favor, tente novamente.",
        icon: "error",
      });
    })
    .always(function () {
      clickedElement.prop("disabled", false);
    });
}

function dislikePost(event) {
  event.preventDefault();

  const clickedElement = $(event.target);
  const postId = getPostIdFromElement(clickedElement);

  clickedElement.prop("disabled", true);
  $.ajax({
    type: "POST",
    url: `/posts/${postId}/dislike`,
  })
    .done(function () {
      decrementLikeCount(clickedElement);
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao descurtir a publicação. Por favor, tente novamente.",
        icon: "error",
      });
    })
    .always(function () {
      clickedElement.prop("disabled", false);
    });
}

function updatePost(event) {
  event.preventDefault();

  const clickedElement = $(event.target);
  const postId = clickedElement.data("post-id");

  clickedElement.prop("disabled", true);
  $.ajax({
    type: "PUT",
    url: `/posts/${postId}`,
    data: {
      title: $("#title").val(),
      content: $("#content").val(),
    },
  })
    .done(function () {
      Swal.fire({
        title: "Sucesso!",
        text: "Publicação editada com sucesso!",
        icon: "success",
      }).then(function () {
        window.location = "/home";
      });
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao editar a publicação. Por favor, tente novamente.",
        icon: "error",
      });
    })
    .always(function () {
      clickedElement.prop("disabled", false);
    });
}

function deletePost(event) {
  event.preventDefault();

  Swal.fire({
    title: "Tem certeza?",
    text: "Essa ação não pode ser desfeita!",
    icon: "warning",
    showCancelButton: true,
    cancelButtonText: "Cancelar",
    cancelButtonColor: "#3085d6",
    confirmButtonText: "Sim, deletar!",
    confirmButtonColor: "#d33",
  }).then((result) => {
    if (!result.value) return;
    performDelete(event);
  });
}

function performDelete(event) {
  const clickedElement = $(event.target);
  const postElement = clickedElement.closest("div");
  const postId = getPostIdFromElement(clickedElement);

  clickedElement.prop("disabled", true);
  $.ajax({
    type: "DELETE",
    url: `/posts/${postId}`,
  })
    .done(function () {
      postElement.fadeOut("slow", function () {
        postElement.remove();
      });
    })
    .fail(function () {
      Swal.fire({
        title: "Erro!",
        text: "Erro ao deletar a publicação. Por favor, tente novamente.",
        icon: "error",
      });
    });
}

function getPostIdFromElement(element) {
  return element.closest("div").data("post-id");
}

function incrementLikeCount(element) {
  const likeCountElement = element.next("span");
  const currentLikeCount = parseInt(likeCountElement.text());
  likeCountElement.text(currentLikeCount + 1);
  // Toggle the like button to indicate the post has been liked
  element
    .addClass("dislike-post")
    .addClass("text-danger")
    .removeClass("like-post");
}

function decrementLikeCount(element) {
  const likeCountElement = element.next("span");
  const currentLikeCount = parseInt(likeCountElement.text());
  likeCountElement.text(currentLikeCount - 1);
  // Toggle the like button to indicate the post has been disliked
  element
    .removeClass("dislike-post")
    .removeClass("text-danger")
    .addClass("like-post");
}
