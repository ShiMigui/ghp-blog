(function () {
  "use strict";

  var STORAGE_KEY = "ghp-blog-theme";
  var button = document.querySelector(".theme-toggle");
  if (!button) return;

  function isDark() {
    return document.documentElement.classList.contains("dark");
  }

  function sync() {
    button.setAttribute("aria-pressed", isDark() ? "true" : "false");
    button.setAttribute(
      "aria-label",
      isDark() ? "Ativar tema claro" : "Ativar tema escuro"
    );
  }

  sync();

  button.addEventListener("click", function () {
    var dark = !isDark();
    document.documentElement.classList.toggle("dark", dark);
    document.documentElement.classList.toggle("light", !dark);
    try {
      localStorage.setItem(STORAGE_KEY, dark ? "dark" : "light");
    } catch (error) {
      /* storage may be unavailable; the theme still applies for this visit */
    }
    sync();
  });
})();
