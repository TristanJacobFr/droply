const list = document.getElementById("my-files-list");
const status = document.getElementById("my-files-status");

const loadMore = document.getElementById("load-more-files");
let nextCursor = "";

async function loadMyFiles() {
  loadMore.disabled = true;
  try {
    const url = new URL("/api/v1/me/files", window.location.origin);
    if (nextCursor) url.searchParams.set("cursor", nextCursor);
    const response = await fetch(url, { credentials: "include" });
    if (response.status === 401) {
      status.textContent = "Connectez-vous pour voir vos fichiers.";
      return;
    }
    if (!response.ok) throw new Error("Impossible de charger vos fichiers.");

    const files = await response.json();
    if (files.length === 0 && !nextCursor) {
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
      const description = document.createElement("div");
      description.append(link, expiration);
      const remove = document.createElement("button");
      remove.type = "button";
      remove.className = "danger-button";
      remove.textContent = "Supprimer";
      remove.addEventListener("click", async () => {
        remove.disabled = true;
        try {
          if (await window.droplyDeleteFile(file.fileId, file.name)) {
            item.remove();
            status.textContent = list.children.length ? "Fichier supprimé." : "Aucun fichier sur cette page.";
            status.dataset.error = "false";
          }
        } catch (error) {
          status.textContent = error.message;
          status.dataset.error = "true";
        } finally {
          remove.disabled = false;
        }
      });
      item.append(description, remove);
      list.append(item);
    }
    list.hidden = false;
    nextCursor = response.headers.get("X-Next-Cursor") || "";
    loadMore.hidden = !nextCursor;
    status.textContent = "";
    status.dataset.error = "false";
  } catch (error) {
    status.textContent = error.message;
    status.dataset.error = "true";
  } finally {
    loadMore.disabled = false;
  }
}

loadMore.addEventListener("click", loadMyFiles);
loadMyFiles();
