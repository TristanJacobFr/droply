(() => {
  const overview = document.getElementById("admin-overview");
  const overviewStatus = document.getElementById("admin-overview-status");
  const filesStatus = document.getElementById("admin-files-status");
  const rows = document.getElementById("admin-files-list");
  const table = document.getElementById("admin-table-container");
  const loadMore = document.getElementById("admin-load-more");
  const refresh = document.getElementById("admin-refresh");
  const number = new Intl.NumberFormat("fr-FR");
  const labels = { ready: "Disponible", expired: "Expiré", pending: "En cours", deleting: "Suppression" };
  let cursor = "";
  let loading = false;

  const setText = (id, value) => { document.getElementById(id).textContent = value; };

  function formatBytes(bytes) {
    if (bytes == null) return "Inconnue";
    const units = ["o", "Kio", "Mio", "Gio", "Tio"];
    let unit = 0;
    while (bytes >= 1024 && unit < units.length - 1) {
      bytes /= 1024;
      unit++;
    }
    return `${new Intl.NumberFormat("fr-FR", { maximumFractionDigits: 1 }).format(bytes)} ${units[unit]}`;
  }

  function showStatus(element, message, error = false) {
    element.textContent = message;
    element.dataset.error = String(error);
  }

  async function adminFetch(path, options = {}) {
    const response = await fetch(path, { ...options, credentials: "same-origin", cache: "no-store" });
    if (response.status === 401 || response.status === 403) {
      overview.hidden = true;
      table.hidden = true;
      rows.replaceChildren();
      loadMore.hidden = true;
      throw new Error(response.status === 401 ? "Votre session a expiré. Reconnectez-vous." : "Accès administrateur refusé.");
    }
    if (!response.ok) throw new Error("Cette opération a échoué. Réessayez.");
    return response;
  }

  async function loadOverview() {
    try {
      const response = await adminFetch("/api/v1/admin/overview");
      const data = await response.json();
      setText("admin-uptime", `En ligne depuis ${number.format(Math.floor(data.uptimeSeconds / 60))} min`);
      setText("admin-storage-used", formatBytes(data.reservedBytes));
      const progress = document.getElementById("admin-storage-progress");
      progress.hidden = !data.maxStorageBytes;
      progress.value = data.maxStorageBytes ? Math.min(100, data.reservedBytes / data.maxStorageBytes * 100) : 0;
      setText("admin-storage-limit", data.maxStorageBytes ? `Capacité ${formatBytes(data.maxStorageBytes)} · réservations incluses` : "Quota global désactivé");
      setText("admin-active-files", number.format(data.activeFiles));
      setText("admin-total-files", `${number.format(data.totalFiles)} au total`);
      setText("admin-expired-files", number.format(data.expiredFiles));
      setText("admin-deleting-files", `${number.format(data.deletingFiles)} en suppression`);
      setText("admin-pending-files", number.format(data.pendingFiles));
      setText("admin-upload-success", `${number.format(data.runtime.uploads_success_total)} uploads réussis depuis le démarrage`);
      setText("admin-accounts", number.format(data.accounts));
      setText("admin-admins", `${number.format(data.admins)} administrateur(s)`);
      setText("admin-sessions", number.format(data.activeSessions));
      setText("admin-requests", number.format(data.runtime.requests_total));
      setText("admin-errors", number.format(data.runtime.server_errors_total));
      setText("admin-traffic", `${formatBytes(data.runtime.response_bytes_total)} envoyés`);
      overview.hidden = false;
      showStatus(overviewStatus, "");
    } catch (error) {
      overview.hidden = true;
      showStatus(overviewStatus, error.message, true);
    }
  }

  function cell(text) {
    const td = document.createElement("td");
    td.textContent = text;
    return td;
  }

  function renderFile(file) {
    const row = document.createElement("tr");
    const name = document.createElement("td");
    const label = document.createElement(file.available ? "a" : "strong");
    label.textContent = file.name;
    if (file.available) {
      const url = new URL("/file.html", window.location.origin);
      url.searchParams.set("id", file.fileId);
      label.href = url.href;
    }
    const id = document.createElement("small");
    id.textContent = file.fileId;
    name.append(label, id);

    const state = document.createElement("td");
    const badge = document.createElement("span");
    badge.className = `state-badge state-${Object.hasOwn(labels, file.state) ? file.state : "unknown"}`;
    badge.textContent = labels[file.state] || "Indéterminé";
    state.append(badge);
    const action = document.createElement("td");
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "danger-button";
    remove.textContent = file.state === "pending" ? "Annuler" : "Supprimer";
    remove.setAttribute("aria-label", `Supprimer ${file.name}`);
    remove.addEventListener("click", async () => {
      if (!window.confirm(`Supprimer définitivement « ${file.name} » ?`)) return;
      remove.disabled = true;
      try {
        const response = await adminFetch(`/api/v1/admin/files/${encodeURIComponent(file.fileId)}`, { method: "DELETE" });
        if (response.status === 202) {
          badge.className = "state-badge state-deleting";
          badge.textContent = labels.deleting;
          remove.textContent = "Planifiée";
          showStatus(filesStatus, "Transfert annulé. Le nettoyage est planifié.");
        } else {
          row.remove();
          showStatus(filesStatus, "Fichier supprimé.");
        }
        setText("admin-files-count", `${number.format(rows.children.length)} affiché(s)`);
        await loadOverview();
      } catch (error) {
        remove.disabled = false;
        showStatus(filesStatus, error.message, true);
      }
    });
    action.append(remove);
    row.append(name, cell(file.state === "pending" ? "—" : file.author),
      cell(formatBytes(file.size) + (file.state === "pending" ? " réservés" : "")), state,
      cell(new Date(file.expiresAt).toLocaleString("fr-FR", { dateStyle: "medium", timeStyle: "short" })), action);
    rows.append(row);
  }

  async function loadFiles(reset = false) {
    if (loading) return;
    loading = true;
    refresh.disabled = true;
    loadMore.disabled = true;
    try {
      const url = new URL("/api/v1/admin/files", window.location.origin);
      if (!reset && cursor) url.searchParams.set("cursor", cursor);
      const response = await adminFetch(url);
      const files = await response.json();
      if (reset) rows.replaceChildren();
      for (const file of files) renderFile(file);
      cursor = response.headers.get("X-Next-Cursor") || "";
      loadMore.hidden = !cursor;
      table.hidden = rows.children.length === 0;
      setText("admin-files-count", `${number.format(rows.children.length)} affiché(s)`);
      showStatus(filesStatus, rows.children.length ? "" : "Aucun fichier enregistré.");
    } catch (error) {
      showStatus(filesStatus, error.message, true);
    } finally {
      loading = false;
      refresh.disabled = false;
      loadMore.disabled = false;
    }
  }

  refresh.addEventListener("click", () => { loadOverview(); loadFiles(true); });
  loadMore.addEventListener("click", () => loadFiles());
  loadOverview();
  loadFiles(true);
})();
