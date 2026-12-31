const list = document.getElementById("my-files-list");
const status = document.getElementById("my-files-status");

async function loadMyFiles() {
  try {
    const response = await fetch("/api/v1/me/files", { credentials: "include" });
    if (response.status === 401) {
      status.textContent = "Connectez-vous pour voir vos fichiers.";
      return;
    }
    if (!response.ok) throw new Error("Impossible de charger vos fichiers.");

    const files = await response.json();
    if (files.length === 0) {
      status.textContent = "Vous n’avez aucun fichier disponible.";
      return;
    }

    for (const file of files) {
      const item = document.createElement("li");
      const link = document.createElement("a");
      const expiration = document.createElement("span");
      const pageUrl = new URL("./file.html", window.location.href);
      pageUrl.searchParams.set("id", file.fileId);
      link.href = pageUrl.href;
      link.textContent = file.name;
      expiration.textContent = `Disponible jusqu’au ${new Date(file.expiresAt).toLocaleString("fr-FR", {
        dateStyle: "medium",
        timeStyle: "short",
      })}`;
      item.append(link, expiration);
      list.append(item);
    }
    list.hidden = false;
    status.textContent = "";
  } catch (error) {
    status.textContent = error.message;
    status.dataset.error = "true";
  }
}

loadMyFiles();
