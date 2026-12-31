window.droplyDeleteFile = async function (fileId, name) {
  if (!window.confirm(`Supprimer définitivement « ${name} » ?`)) return false;
  const response = await fetch(`/api/v1/files/${encodeURIComponent(fileId)}`, {
    method: "DELETE", credentials: "include",
  });
  if (response.status === 401) throw new Error("Connectez-vous pour supprimer ce fichier.");
  if (response.status === 404) throw new Error("Ce fichier est introuvable ou ne vous appartient pas.");
  if (!response.ok) throw new Error("Impossible de supprimer ce fichier. Réessayez plus tard.");
  return true;
};
