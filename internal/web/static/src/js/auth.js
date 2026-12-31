(() => {
  const apiUrl = "/api/v1";
  const loginButton = document.getElementById("login-button");
  const logoutButton = document.getElementById("logout-button");
  const myFilesLink = document.getElementById("my-files-link");
  const adminLink = document.getElementById("admin-link");
  const name = document.getElementById("auth-name");
  const status = document.getElementById("auth-status");

  function showAccount(account) {
    name.textContent = account?.displayName || "";
    name.hidden = !account;
    loginButton.hidden = Boolean(account);
    logoutButton.hidden = !account;
    myFilesLink.hidden = !account;
    if (adminLink) adminLink.hidden = account?.accountType !== "admin";
    if (!account) {
      const deleteButton = document.getElementById("delete-file-button");
      if (deleteButton) deleteButton.hidden = true;
    }
    status.textContent = "";
    status.dataset.error = "false";
  }

  async function loadSession() {
    try {
      const response = await fetch(`${apiUrl}/auth/me`, { credentials: "include" });
      if (response.status === 401) {
        showAccount(null);
        return;
      }
      if (!response.ok) throw new Error("Impossible de vérifier la session.");
      showAccount(await response.json());
    } catch (error) {
      status.textContent = error.message;
      status.dataset.error = "true";
      loginButton.hidden = false;
    }
  }

  loginButton.addEventListener("click", () => {
    const loginUrl = new URL(`${apiUrl}/auth/discord`, window.location.origin);
    loginUrl.searchParams.set("return_to", window.location.pathname + window.location.search + window.location.hash);
    window.location.assign(loginUrl.href);
  });

  logoutButton.addEventListener("click", async () => {
    logoutButton.disabled = true;
    try {
      const response = await fetch(`${apiUrl}/auth/logout`, { method: "POST", credentials: "include" });
      if (!response.ok) throw new Error("Impossible de se déconnecter.");
      showAccount(null);
      if (document.getElementById("my-files-list") || window.location.pathname === "/admin") window.location.replace("/");
    } catch (error) {
      status.textContent = error.message;
      status.dataset.error = "true";
    } finally {
      logoutButton.disabled = false;
    }
  });

  const pageUrl = new URL(window.location.href);
  const authError = pageUrl.searchParams.get("auth") === "error";
  if (authError) {
    pageUrl.searchParams.delete("auth");
    window.history.replaceState(null, "", pageUrl.href);
  }
  loadSession().then(() => {
    if (authError) {
      status.textContent = "Connexion annulée ou impossible.";
      status.dataset.error = "true";
    }
  });
})();
