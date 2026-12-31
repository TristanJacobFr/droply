# Droply

Droply est un service de partage temporaire de fichiers. Le serveur Gin sert
l'API et le frontend sur la même origine, avec une base SQLite et un stockage local.

## Démarrage

Copier `.env.example` dans `.env` et renseigner les identifiants Discord.
Le callback OAuth local est `http://localhost:8080/auth/callback/discord/`.
En production, configurer une URL HTTPS correspondant à l'origine publique.

```sh
go run ./cmd/server
```

Ouvrir http://localhost:8080. Les fichiers, la base et ses fichiers WAL se trouvent
dans `DATA_DIR` (par défaut `data/`). Les migrations s'appliquent automatiquement
au démarrage.

Pour nettoyer les fichiers et les sessions expirées, programmer la commande
suivante avec le même `DATA_DIR` et la même configuration que le serveur.

```sh
go run ./cmd/purge
```

## Architecture

```text
cmd/server, cmd/purge,           Points d'entrée
cmd/account-role
internal/admin                  Vue d'ensemble administrative
internal/app                    Assemblage et cycle de vie
internal/config                 Chargement et validation des paramètres
internal/files                  Règles des fichiers, upload, lecture, purge
internal/identity               Comptes, sessions, tokens et connexion OAuth
internal/adapters/sqlite        Repositories et migrations
internal/adapters/storage/local Stockage physique
internal/adapters/oauth/discord Fournisseur OAuth
internal/httpapi                Routage, handlers et middlewares
internal/web                    Pages et assets embarqués
internal/metrics                Compteurs techniques
```

Les modules `files` et `identity` définissent leurs interfaces et dépendent
uniquement de la bibliothèque standard. Le package `app` assemble les
implémentations techniques. Les handlers HTTP appellent les services et
traduisent les erreurs métier en statuts HTTP.

Pour ajouter un stockage distant, implémenter `files.Storage` et le connecter
dans `app`. Pour ajouter un fournisseur OAuth, implémenter `identity.Provider`.
Les règles de conservation et de taille des fichiers se trouvent dans
`files.Policy`. Les autorisations liées aux fichiers doivent également être
gérées par ce module lorsque de nouvelles opérations sont ajoutées.

## Configuration

| Variable | Défaut | Description |
|---|---|---|
| `DATA_DIR` | `data` | Base et fichiers |
| `PORT` | `8080` | Port HTTP |
| `TRUSTED_PROXIES` | `127.0.0.1,::1` | IP/CIDR autorisés à transmettre l'IP client. Vide désactive la confiance proxy. |
| `MAX_UPLOAD_BYTES` | 2 Gio | Taille maximale d'un fichier |
| `MAX_STORAGE_BYTES` | 20 Gio | Capacité totale réservée et stockée. 0 désactive cette limite. |
| `MAX_CONCURRENT_UPLOADS` | 4 | Transferts simultanés par instance |
| `SESSION_DURATION` | 720h | Durée de validité d'une session |
| `OAUTH_TIMEOUT` | 15s | Délai maximal de récupération OAuth |
| `READ_HEADER_TIMEOUT` | 10s | Délai de lecture des headers |
| `TRANSFER_TIMEOUT` | 30m | Délai de lecture/écriture HTTP |
| `IDLE_TIMEOUT` | 60s | Délai des connexions inactives |
| `SHUTDOWN_TIMEOUT` | 5s | Délai de l'arrêt gracieux |
| `METRICS_ADDR` | désactivé | Adresse loopback et port du serveur de métriques JSON |

Les paramètres `RATE_LIMIT_{GLOBAL,UPLOAD,AUTH,DOWNLOAD}_RPS` et
`RATE_LIMIT_{GLOBAL,UPLOAD,AUTH,DOWNLOAD}_BURST` permettent de régler les
limites HTTP. Les valeurs par défaut figurent dans `.env.example`.

Le quota global réserve jusqu'à la limite d'un fichier avant de lire son contenu.
La capacité restante est libérée à la validation ou à la purge. Adapter le
quota à l'espace disque disponible sur le serveur. Les uploads restent publics
par lien et peuvent être anonymes ou associés à un compte.

## API

Les routes historiques restent sous `/api/v1`.

- `POST /upload` reçoit le multipart `file` et éventuellement `duration` (`1h`, `24h`). L'ordre des champs est libre.
- `GET /files/:fileId` retourne les métadonnées et indique si le compte courant peut supprimer le fichier.
- `DELETE /files/:fileId` supprime un fichier appartenant au compte authentifié.
- `GET /download/:fileId` renvoie le contenu.
- `GET /auth/me` retourne le compte authentifié.
- `POST /auth/logout` révoque la session.
- `GET /me/files?limit=100&cursor=…` retourne les fichiers actifs du compte.

La liste conserve sa réponse JSON sous forme de tableau. La taille de page
par défaut est 100, avec un maximum de 200. Lorsque la réponse contient le header
`X-Next-Cursor`, transmettre sa valeur en paramètre `cursor` pour la page suivante.

Les erreurs JSON contiennent le champ historique `error` et un `code` stable.

## Administration et suppression de fichiers

Les utilisateurs authentifiés peuvent supprimer leurs propres fichiers dans
« Mes fichiers » ou sur la page du fichier. La suppression révoque immédiatement
l'accès au lien, retire le contenu physique et libère la capacité réservée.
Si le stockage échoue pendant la suppression, la purge suivante peut terminer
le nettoyage. Les uploads anonymes n'ont pas de compte propriétaire. Ils
peuvent être supprimés par un administrateur.

Les comptes reçoivent le rôle `user` lors de leur première connexion. Pour
attribuer le rôle `admin`, le compte doit d'abord se connecter avec Discord.
Depuis la racine du projet, en utilisant le même `DATA_DIR` que le serveur,
l'opérateur peut promouvoir le compte par son identifiant **Discord** :

```sh
go run ./cmd/account-role -discord-id IDENTIFIANT_DISCORD -role admin
```

En production, le binaire `bin/droply-account-role` est installé par le workflow
de déploiement. Exécuter la commande depuis `/opt/droply` avec la configuration
du service. Pour retirer le rôle, utiliser `-role user`. Le nouveau rôle est
pris en compte dès la requête suivante, y compris pour les sessions existantes.

L'interface `/admin` et les routes suivantes exigent le rôle `admin` :

- `GET /api/v1/admin/overview` retourne l'état du stockage, les fichiers par
  état, les comptes, les sessions actives et les compteurs HTTP.
- `GET /api/v1/admin/files?limit=100&cursor=…` liste tous les fichiers,
  y compris anonymes, expirés et en cours de transfert.
- `DELETE /api/v1/admin/files/:fileId` supprime un fichier quel que soit
  son auteur. Pour un upload en cours, la publication est annulée et
  le nettoyage est planifié (`202 Accepted`).

Les fichiers disponibles peuvent être consultés et téléchargés via leur page
habituelle. Les fichiers expirés restent listés jusqu'à leur purge et leur
contenu n'est plus accessible.


## Stockage et migrations

Les uploads sont réservés en base dans l'état `pending`, écrits progressivement
dans le stockage, puis publiés dans l'état `ready`. Les uploads interrompus
passent en `deleting` ou expirent automatiquement. La purge peut reprendre une
suppression interrompue et retire aussi les sessions expirées.

Les migrations historiques conservent leurs identifiants `migrations/*.sql`.
Les nouvelles migrations normalisent les dates en UTC, ajoutent les tailles,
les états, les index et la comptabilité du stockage. Au démarrage, les fichiers
historiques existants reçoivent leur taille réelle à partir du stockage local.
Une ancienne ligne dont le contenu physique est manquant reste comptabilisée
au maximum historique de 2 Gio jusqu'à sa purge.

Avant le premier déploiement de cette version, sauvegarder la base SQLite
(cohérente avec son WAL) et le répertoire des fichiers. Les dates écrites par
les anciens binaires n'utilisent pas la nouvelle convention UTC fixe. Restaurer
la sauvegarde avec le binaire précédent si un retour à l'ancienne version
est nécessaire. La colonne historique `author` reste conservée pour éviter
de perdre les anciennes données. Les fichiers orphelins antérieurs au nouveau
cycle de vie ne sont pas supprimés automatiquement.

## Vérification et déploiement

```sh
go test ./...
go test -race -cover ./...
go vet ./...
go mod verify
```

La CI vérifie les pull requests et les pushes sur `main`. Les tags
`v*.*.*` déclenchent le pipeline de déploiement ARM64.

Le déploiement vérifie `/healthz` après redémarrage de systemd (curl requis
sur le VPS). Si le port est personnalisé, définir la variable de dépôt GitHub
`DROPLY_HEALTH_URL` avec l'URL de santé locale du serveur.

Les logs HTTP sont structurés et utilisent un identifiant de requête dans
`X-Request-ID`. Les paramètres de requêtes OAuth et les identifiants des
fichiers sont exclus des logs d'accès. L'endpoint `/healthz` contrôle la
connectivité SQLite. Lorsque `METRICS_ADDR` est défini, `/metrics` sur ce
listener local expose les compteurs HTTP et d'upload ainsi que la capacité
réservée et le nombre de fichiers expirés.

La version affichée en bas des pages vient de `internal/web/VERSION`. Mettre
ce fichier à jour avant de compiler une nouvelle version.
