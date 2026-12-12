(function () {
  "use strict";

  var editor = document.querySelector("[data-markdown-editor]");
  if (!editor) return;

  var source = editor.querySelector("[data-markdown-source]");
  var preview = editor.querySelector("[data-markdown-preview]");
  var timer = null;

  function cookieValue(name) {
    var parts = document.cookie.split(";");
    for (var i = 0; i < parts.length; i += 1) {
      var item = parts[i].trim();
      if (item.indexOf(name + "=") === 0) {
        return decodeURIComponent(item.slice(name.length + 1));
      }
    }
    return "";
  }

  function render() {
    if (!source || !preview) return;
    var body = new URLSearchParams();
    body.set("content", source.value);
    fetch("/admin/preview", {
      method: "POST",
      headers: {
        "Content-Type": "application/x-www-form-urlencoded",
        "X-CSRF-Token": cookieValue("csrf_token")
      },
      body: body.toString()
    })
      .then(function (response) {
        if (!response.ok) throw new Error("preview failed");
        return response.text();
      })
      .then(function (html) {
        preview.innerHTML = html;
      })
      .catch(function () {
        preview.textContent = "Prévia indisponível no momento.";
      });
  }

  if (source) {
    source.addEventListener("input", function () {
      window.clearTimeout(timer);
      timer = window.setTimeout(render, 350);
    });
    render();
  }

  var coverForm = document.querySelector("[data-cover-form]");
  var coverInput = coverForm && coverForm.querySelector('input[type="file"]');
  var coverPreview = document.querySelector("[data-cover-preview]");
  if (coverInput && coverPreview) {
    coverInput.addEventListener("change", function () {
      var file = coverInput.files && coverInput.files[0];
      if (!file) return;
      var reader = new FileReader();
      reader.onload = function () {
        if (typeof reader.result === "string") {
          coverPreview.innerHTML = "";
          var image = document.createElement("img");
          image.src = reader.result;
          image.alt = "Prévia da nova capa";
          image.className = "cover-preview";
          coverPreview.parentNode.insertBefore(image, coverPreview);
          coverPreview.remove();
        }
      };
      reader.readAsDataURL(file);
    });
  }
})();
