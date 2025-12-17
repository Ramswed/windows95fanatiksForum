(function () {
  "use strict";

  function initLightbox() {
    let overlay = document.getElementById("image-lightbox-overlay");
    if (!overlay) {
      overlay = document.createElement("div");
      overlay.id = "image-lightbox-overlay";
      overlay.className = "image-lightbox-overlay";
      overlay.innerHTML = `
        <div class="image-lightbox-container">
          <div class="image-lightbox-header">
            <div class="image-lightbox-title">Image Viewer</div>
            <button class="image-lightbox-close" onclick="closeImageLightbox()">X</button>
          </div>
          <div class="image-lightbox-content">
            <img id="lightbox-image" class="image-lightbox-img" src="" alt="Full size image" />
          </div>
        </div>
      `;
      document.body.appendChild(overlay);
    }

    const postImages = document.querySelectorAll(".post-image, .mypost-image");
    postImages.forEach(function (img) {
      if (!img.dataset.lightboxInitialized) {
        img.dataset.lightboxInitialized = "true";
        img.addEventListener("click", function (e) {
          e.preventDefault();
          e.stopPropagation();
          openImageLightbox(this.src);
        });
      }
    });
  }

  window.openImageLightbox = function (imageSrc) {
    const overlay = document.getElementById("image-lightbox-overlay");
    const img = document.getElementById("lightbox-image");
    if (overlay && img) {
      img.src = imageSrc;
      overlay.classList.add("active");
      document.body.style.overflow = "hidden";
    }
  };

  window.closeImageLightbox = function () {
    const overlay = document.getElementById("image-lightbox-overlay");
    if (overlay) {
      overlay.classList.remove("active");
      document.body.style.overflow = "";
    }
  };

  document.addEventListener("click", function (e) {
    const overlay = document.getElementById("image-lightbox-overlay");
    if (overlay && overlay.classList.contains("active")) {
      if (
        e.target === overlay ||
        e.target.classList.contains("image-lightbox-overlay")
      ) {
        closeImageLightbox();
      }
    }
  });

  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape" || e.keyCode === 27) {
      closeImageLightbox();
    }
  });

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initLightbox);
  } else {
    initLightbox();
  }

  function setupObserver() {
    if (!document.body) {
      if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", setupObserver);
      } else {
        setTimeout(setupObserver, 100);
      }
      return;
    }

    const observer = new MutationObserver(function (mutations) {
      initLightbox();
    });

    observer.observe(document.body, {
      childList: true,
      subtree: true,
    });
  }

  setupObserver();
})();
