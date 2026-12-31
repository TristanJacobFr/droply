const status = document.getElementById("file-status");
const details = document.getElementById("file-details");
const downloadButton = document.getElementById("download-button");
const deleteButton = document.getElementById("delete-file-button");
const fileId = new URLSearchParams(window.location.search).get("id");
const apiUrl = "/api/v1";

async function loadFile() {
  if (!fileId) {
    status.textContent = "Lien de fichier invalide.";
    status.dataset.error = "true";
    return;
  }

  try {
    const response = await fetch(`${apiUrl}/files/${encodeURIComponent(fileId)}`);
    if (response.status === 404) throw new Error("Ce fichier est introuvable ou a expiré.");
    if (!response.ok) throw new Error("Impossible de charger ce fichier.");

    const file = await response.json();
    document.getElementById("file-name").textContent = file.name;
    document.getElementById("file-author").textContent = file.author;
    document.getElementById("file-size").textContent = `${new Intl.NumberFormat("fr-FR").format(file.size)} octets`;
    document.getElementById("file-expiration").textContent = new Date(file.expiresAt).toLocaleString("fr-FR", {
      dateStyle: "medium",
      timeStyle: "short",
    });
    downloadButton.href = `${apiUrl}/download/${encodeURIComponent(fileId)}`;
    details.hidden = false;
    downloadButton.hidden = false;
    deleteButton.hidden = !file.canDelete;
    deleteButton.onclick = async () => {
      deleteButton.disabled = true;
      try {
        if (await window.droplyDeleteFile(fileId, file.name)) {
          details.hidden = true;
          downloadButton.hidden = true;
          deleteButton.hidden = true;
          status.textContent = "Fichier supprimé.";
          status.dataset.error = "false";
        }
      } catch (error) {
        status.textContent = error.message;
        status.dataset.error = "true";
      } finally {
        deleteButton.disabled = false;
      }
    };
    status.textContent = "";
	document.title = `${file.name} · Droply`
  } catch (error) {
    status.textContent = error.message;
    status.dataset.error = "true";
  }
}

loadFile();
