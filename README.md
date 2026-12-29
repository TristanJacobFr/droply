# Droply

Le serveur Gin sert les pages, les fichiers CSS/JS et l'API sur la même origine.
Le front se trouve dans `back/internal/web/static` et est intégré au binaire Go.

Depuis `back/`, renseigner `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET` et
`DISCORD_REDIRECT_URI` (par exemple
`http://localhost:8080/auth/callback/discord/`), puis lancer :

```sh
go run ./cmd/server
```

Ouvrir `http://localhost:8080`. L'API reste disponible sous `/api/v1`.
Les fichiers envoyés et la base SQLite sont enregistrés dans `back/data`.
