const form = document.getElementById("upload-form");
const button = form.querySelector(".upload-button");
const status = document.getElementById("upload-status");
const fileLink = document.getElementById("file-link");
const apiUrl = "/api/v1";

form.addEventListener("submit", async (event) => {
  event.preventDefault();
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
    if (!response.ok) throw new Error("Échec de l’envoi");

    const { fileId } = await response.json();
    if (!fileId) throw new Error("Réponse invalide du serveur");

    const pageUrl = new URL("./file.html", window.location.href);
    pageUrl.searchParams.set("id", fileId);
    fileLink.href = pageUrl.href;
    fileLink.hidden = false;
    status.textContent = "Fichier envoyé. Sa page est prête :";
    form.reset();
  } catch (error) {
    status.dataset.error = "true";
    status.textContent = error.message;
  } finally {
    button.disabled = false;
    button.textContent = "Envoyer le fichier";
  }
});
