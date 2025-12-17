document.addEventListener("DOMContentLoaded", function () {
  const windowElement = document.querySelector(".window");

  if (
    windowElement &&
    (windowElement.classList.contains("login-window") ||
      windowElement.classList.contains("register-window"))
  ) {
    return;
  }

  const windowPosition =
    JSON.parse(window.localStorage.getItem("window-position")) || {};

  if (
    typeof windowPosition.x === "number" &&
    typeof windowPosition.y === "number"
  ) {
    windowElement.style.left = windowPosition.x + "px";
    windowElement.style.top = windowPosition.y + "px";
  }

  let isDragging = false;
  let offsetX = 0;
  let offsetY = 0;
  const windowTitle = document.querySelector(".window-title");
  windowTitle.addEventListener("mousedown", function (e) {
    isDragging = true;
    offsetX = e.clientX - windowElement.offsetLeft;
    offsetY = e.clientY - windowElement.offsetTop;
  });
  document.addEventListener("mouseup", function (e) {
    isDragging = false;
  });
  document.addEventListener("mousemove", function (e) {
    if (isDragging) {
      const newLeft = e.clientX - offsetX;
      const newTop = Math.min(
        Math.max(0, e.clientY - offsetY),
        window.innerHeight - 70
      );
      windowElement.style.left = newLeft + "px";
      windowElement.style.top = newTop + "px";
      window.localStorage.setItem(
        "window-position",
        JSON.stringify({ x: newLeft, y: newTop })
      );
    }
  });
});

function closeWindow() {
  const windowElement = document.querySelector(".window");
  windowElement.style.display = "none";
  window.localStorage.removeItem("window-position");
}
