function updateTime() {
  const now = new Date();
  const timeString = now.toLocaleTimeString("en-US", {
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
  });
  const timeTextElement = document.getElementById("time-text");
  if (timeTextElement) {
    timeTextElement.textContent = timeString;
  }
}

function toggleStartMenu() {
  const startMenu = document.getElementById("start-menu");
  if (startMenu.style.display === "none") {
    startMenu.style.display = "block";
  } else {
    startMenu.style.display = "none";
  }
}

function toggleLogoutPopup() {
  toggleStartMenu();
  const logoutPopup = document.getElementById("logout-popup");
  const logoutPopupOverlay = document.getElementById("logout-popup-overlay");
  if (logoutPopup.style.display === "none") {
    logoutPopup.style.display = "block";
    logoutPopupOverlay.style.display = "block";
  } else {
    logoutPopup.style.display = "none";
    logoutPopupOverlay.style.display = "none";
  }
}

document.addEventListener("click", function (event) {
  const logoutPopup = document.getElementById("logout-popup");
  const logoutTrigger = document.querySelector(".logout-trigger");
  if (
    logoutPopup.style.display === "block" &&
    !logoutPopup.contains(event.target) &&
    !logoutTrigger.contains(event.target)
  ) {
    toggleLogoutPopup();
  }

  const startMenu = document.getElementById("start-menu");
  const startButton = document.querySelector(".start-button");
  if (
    startMenu.style.display === "block" &&
    !startMenu.contains(event.target) &&
    !startButton.contains(event.target)
  ) {
    toggleStartMenu();
  }
});

document.addEventListener("DOMContentLoaded", function () {
  updateTime();
  setInterval(updateTime, 1000);

  function saveScrollPositions() {
    const scrollData = {};

    scrollData.window =
      window.pageYOffset || document.documentElement.scrollTop;

    document
      .querySelectorAll(".window-content, .content-area")
      .forEach(function (element, index) {
        scrollData["container-" + index] = element.scrollTop;
      });

    sessionStorage.setItem("scrollPositions", JSON.stringify(scrollData));
  }

  function restoreScrollPositions() {
    const savedData = sessionStorage.getItem("scrollPositions");
    if (savedData) {
      try {
        const scrollData = JSON.parse(savedData);

        if (scrollData.window) {
          window.scrollTo(0, scrollData.window);
        }

        document
          .querySelectorAll(".window-content, .content-area")
          .forEach(function (element, index) {
            const key = "container-" + index;
            if (scrollData[key] !== undefined) {
              element.scrollTop = scrollData[key];
            }
          });

        sessionStorage.removeItem("scrollPositions");
      } catch (e) {
        console.error("Failed to restore scroll positions:", e);
      }
    }
  }

  document.addEventListener("submit", function (e) {
    const form = e.target;
    if (form.tagName !== "FORM") return;

    const action = form.getAttribute("action");
    if (!action) return;

    if (
      action === "/like-post" ||
      action === "/dislike-post" ||
      action === "/like-comment" ||
      action === "/dislike-comment" ||
      action === "/delete-comment" ||
      action === "/delete-post"
    ) {
      e.preventDefault();

      const formData = new FormData(form);
      const isDeleteAction = action.includes("/delete-");

      if (isDeleteAction) {
        saveScrollPositions();
        fetch(action, {
          method: "POST",
          headers: {
            "X-Requested-With": "XMLHttpRequest",
          },
          body: formData,
        })
          .then((response) => {
            if (response.ok) {
              window.location.reload();
            } else {
              console.error("Failed to submit action");
            }
          })
          .catch((error) => {
            console.error("Error:", error);
          });
        return;
      }

      fetch(action, {
        method: "POST",
        headers: {
          "X-Requested-With": "XMLHttpRequest",
        },
        body: formData,
      })
        .then((response) => {
          if (response.ok) {
            return response.json();
          } else {
            throw new Error("Failed to submit action");
          }
        })
        .then((data) => {
          if (
            data.success &&
            data.likes !== undefined &&
            data.dislikes !== undefined
          ) {
            const postID = formData.get("post_id");
            const commentID = formData.get("comment_id");

            if (postID) {
              const postContainer = form.closest(".post-card");
              if (postContainer) {
                const likesElement = postContainer.querySelector(
                  ".reaction-value.positive"
                );
                const dislikesElement = postContainer.querySelector(
                  ".reaction-value.negative"
                );
                if (likesElement) {
                  likesElement.textContent = data.likes;
                }
                if (dislikesElement) {
                  dislikesElement.textContent = data.dislikes;
                }
              }
            } else if (commentID) {
              const commentContainer = form.closest(".comment-card");
              if (commentContainer) {
                const likeBtn =
                  commentContainer.querySelector(".like-btn-small");
                const dislikeBtn =
                  commentContainer.querySelector(".dislike-btn-small");
                if (likeBtn) {
                  likeBtn.textContent = "like : " + data.likes;
                }
                if (dislikeBtn) {
                  dislikeBtn.textContent = "dislike : " + data.dislikes;
                }
              }
            }
          }
        })
        .catch((error) => {
          console.error("Error:", error);
        });
      return;
    }

    if (action === "/create-comment") {
      e.preventDefault();

      const formData = new FormData(form);
      const postID = formData.get("post_id");
      const content = formData.get("content");

      if (!content || !content.trim()) {
        return;
      }

      fetch("/create-comment", {
        method: "POST",
        headers: {
          "X-Requested-With": "XMLHttpRequest",
        },
        body: formData,
      })
        .then((response) => {
          if (!response.ok) {
            return response.text().then((text) => {
              console.error("Server error:", response.status, text);
              throw new Error(`Server error: ${response.status} - ${text}`);
            });
          }
          return response.json();
        })
        .then((data) => {
          if (!data) {
            console.error("No data received");
            throw new Error("No data received from server");
          }
          if (!data.success) {
            console.error("Server returned success: false", data);
            throw new Error("Server returned success: false");
          }
          if (!data.comment) {
            console.error("No comment in response", data);
            throw new Error("No comment in response");
          }
          if (data.success && data.comment) {
            const comment = data.comment;

            const postContainer = form.closest(".post-card");
            if (!postContainer) return;

            let commentsSection =
              postContainer.querySelector(".comments-section");
            if (!commentsSection) {
              const commentFormBox =
                postContainer.querySelector(".comment-form-box");
              commentsSection = document.createElement("div");
              commentsSection.className = "comments-section";
              commentsSection.innerHTML = `
                  <div class="comments-header">
                    <img src="/static/icons/Dialog.ico" alt="Comments" width="20" height="20" />
                    <h4>Comments (1)</h4>
                  </div>
                `;
              commentFormBox.parentNode.insertBefore(
                commentsSection,
                commentFormBox.nextSibling
              );
            }

            const date = new Date(comment.created_at);
            const formattedDate = date.toLocaleDateString("en-US", {
              month: "short",
              day: "numeric",
              year: "numeric",
              hour: "numeric",
              minute: "2-digit",
              hour12: true,
            });

            const currentUsername = form.getAttribute("data-current-username");
            const isAuthor =
              currentUsername &&
              comment.author &&
              comment.author.username === currentUsername;

            let editDeleteButtons = "";
            if (isAuthor) {
              editDeleteButtons = `
                  <a href="/edit-comment?id=${comment.id}" class="action-btn-small" style="text-decoration: none; display: inline-block;">✏️ Edit</a>
                  <form action="/delete-comment" method="post" style="display: inline">
                    <input type="hidden" name="comment_id" value="${comment.id}" />
                    <button type="submit" class="action-btn-small delete-btn-small" onclick="return confirm('Are you sure you want to delete this comment?')">🗑️ Delete</button>
                  </form>
                `;
            }

            const commentHTML = `
                <div class="comment-card" id="comment-${comment.id}">
                  <div class="comment-header-box">
                    <div class="comment-author">
                      <span class="comment-author-label">By:</span>
                      <a href="/profile/${
                        comment.author.username
                      }" class="comment-author-link">${escapeHtml(
              comment.author.username
            )}</a>
                    </div>
                    <span class="comment-date">${formattedDate}</span>
                  </div>
                  <div class="comment-content-large">${escapeHtml(
                    comment.content
                  )}</div>
                  <div class="comment-actions-box">
                    <form action="/like-comment" method="post" style="display: inline">
                      <input type="hidden" name="comment_id" value="${
                        comment.id
                      }" />
                      <button type="submit" class="action-btn-small like-btn-small">👍 ${
                        comment.likes
                      }</button>
                    </form>
                    <form action="/dislike-comment" method="post" style="display: inline">
                      <input type="hidden" name="comment_id" value="${
                        comment.id
                      }" />
                      <button type="submit" class="action-btn-small dislike-btn-small">👎 ${
                        comment.dislikes
                      }</button>
                    </form>
                    ${editDeleteButtons}
                  </div>
                </div>
              `;

            const commentsHeader =
              commentsSection.querySelector(".comments-header");
            const tempDiv = document.createElement("div");
            tempDiv.innerHTML = commentHTML;
            commentsSection.insertBefore(
              tempDiv.firstElementChild,
              commentsHeader.nextSibling
            );

            const commentCount =
              commentsSection.querySelectorAll(".comment-card").length;
            const countElement = commentsSection.querySelector(
              ".comments-header h4"
            );
            if (countElement) {
              countElement.textContent = `Comments (${commentCount})`;
            }

            const postCommentCount = postContainer.querySelector(
              ".reaction-value:not(.positive):not(.negative)"
            );
            if (postCommentCount) {
              const currentCount = parseInt(postCommentCount.textContent) || 0;
              postCommentCount.textContent = currentCount + 1;
            }

            form.reset();

            const newForms = commentsSection.querySelectorAll(
              'form[action="/like-comment"], form[action="/dislike-comment"]'
            );
            newForms.forEach(function (newForm) {
            });
          }
        })
        .catch((error) => {
          console.error("Error:", error);
          alert("Failed to create comment. Please try again.");
        });
      return;
    }
  });

  function escapeHtml(text) {
    const div = document.createElement("div");
    div.textContent = text;
    return div.innerHTML;
  }

  setTimeout(function () {
    restoreScrollPositions();
  }, 150);
});
