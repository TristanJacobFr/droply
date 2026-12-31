const form = document.getElementById("upload-form");
const button = form.querySelector(".upload-button");
const fileInput = document.getElementById("file-input");
const sizeNotice = document.getElementById("file-size-notice");
const status = document.getElementById("upload-status");
const fileLink = document.getElementById("file-link");
const apiUrl = "/api/v1";
const maxFileSize = Number(form.dataset.maxUploadBytes);

function showSizeNotice(visible) {
  sizeNotice.hidden = !visible;
  if (visible) fileInput.setAttribute("aria-invalid", "true");
  else fileInput.removeAttribute("aria-invalid");
}

fileInput.addEventListener("change", () => {
  showSizeNotice(fileInput.files[0]?.size > maxFileSize);
});

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (fileInput.files[0]?.size > maxFileSize) {
    showSizeNotice(true);
    return;
  }
  showSizeNotice(false);
  button.disabled = true;
  button.textContent = "Envoi en cours…";
  status.dataset.error = "false";
  status.textContent = "";
  fileLink.hidden = true;

  try {
    const response = await fetch(`${apiUrl}/upload`, {
      method: "POST",
      body: new FormData(form),
    });
    if (response.status === 413) {
      showSizeNotice(true);
      return;
    }
    if (response.status === 507) throw new Error("L’espace de stockage disponible est insuffisant. Réessayez plus tard.");
    if (response.status === 429) throw new Error("Trop d’envois simultanés. Réessayez dans quelques instants.");
    if (!response.ok) throw new Error("Échec de l’envoi");

    const { fileId } = await response.json();
    if (!fileId) throw new Error("Réponse invalide du serveur");

    const pageUrl = new URL(`./file.html?id=${fileId}`, window.location.href);
    form.reset();
	window.location.replace(pageUrl)
  } catch (error) {
    status.dataset.error = "true";
    status.textContent = error.message;
  } finally {
    button.disabled = false;
    button.textContent = "Envoyer le fichier";
  }
});
