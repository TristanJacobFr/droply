# Droply

Droply is a simple file sharing service written in Go. Upload a file, choose how
long it should be available, and share the download link with anyone.

You can use Droply without an account or sign in with Discord to manage your
own uploads.

Try Droply on the [demo site](https://droply-dev.duckdns.org/).

## Features

- Share files up to 2 GiB by default.
- Keep files available for 1 hour or 24 hours.
- Upload files without signing in.
- Sign in with Discord to view and delete your own files.
- Manage all uploads and check the service status from the admin panel.

Anyone with a download link can access the file until it expires or is deleted.

## Getting started

You need Go (use the version listed in `go.mod`) and a Discord application.

Copy the example configuration file.

```sh
cp .env.example .env
```

Open `.env` and fill in your Discord application ID and secret. Set the
redirect URL to `http://localhost:8080/auth/callback/discord/` in both your
Discord application settings and your `.env` file.

Start the server.

```sh
go run ./cmd/server
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

## Configuration

You can change the settings in `.env`.

| Setting | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | Server port |
| `DATA_DIR` | `data` | Where files and the database are stored |
| `MAX_UPLOAD_BYTES` | 2 GiB | Maximum size of one file |
| `MAX_STORAGE_BYTES` | 20 GiB | Total upload storage limit (0 disables it) |
| `MAX_CONCURRENT_UPLOADS` | 4 | Number of uploads allowed at the same time |
| `SESSION_DURATION` | 720h | How long users stay signed in |

Other settings, such as request limits and timeouts, are listed in
[.env.example](.env.example). Use HTTPS for the Discord redirect URL when
running Droply on a public server.

## Managing files

Signed-in users can find their uploads under **My files**. A file can be
deleted from that page or from its own download page.

Expired uploads and sessions can be cleaned up with this command.

```sh
go run ./cmd/purge
```

Run it regularly using the same data directory as the server.

## Administration

The admin panel is available at `/admin`. Admins can see storage usage,
active and expired files, accounts, sessions, and basic server statistics.
They can also delete any file, including anonymous uploads.

Every new account starts with the `user` role. Once someone has signed in
with Discord, you can make them an admin using their Discord user ID.

```sh
go run ./cmd/account-role -discord-id YOUR_DISCORD_ID -role admin
```

To remove admin access, use `-role user`. Role changes take effect immediately.
On a deployed server, use `bin/droply-account-role` with the same arguments and
the same configuration as Droply.

## Project structure

| Folder | What it contains |
| --- | --- |
| `cmd/` | Server, cleanup and account management commands |
| `internal/app/` | Application setup |
| `internal/config/` | Configuration |
| `internal/files/` | File upload, download and deletion |
| `internal/identity/` | Accounts, login and sessions |
| `internal/admin/` | Admin overview |
| `internal/adapters/` | Database, storage and Discord integration |
| `internal/httpapi/` | HTTP routes and API |
| `internal/web/` | HTML, CSS and JavaScript |
| `internal/metrics/` | Server statistics |

## API

The API is available under `/api/v1`.

| Method and path | Description |
| --- | --- |
| `POST /upload` | Upload a file |
| `GET /files/:fileId` | Get file details |
| `GET /download/:fileId` | Download a file |
| `DELETE /files/:fileId` | Delete your own file |
| `GET /me/files` | List your available files |
| `GET /auth/me` | Get your account |
| `POST /auth/logout` | Sign out |
| `GET /admin/overview` | Get service statistics (admin only) |
| `GET /admin/files` | List all files (admin only) |
| `DELETE /admin/files/:fileId` | Delete any file (admin only) |

Upload requests use the fields `file` and `duration` (`1h` or `24h`).
File lists return up to 100 items by default, with a maximum of 200 per page.
Use the `X-Next-Cursor` response header as the `cursor` parameter to load
the next page.

## Development

Run the tests and check the code with the following commands.

```sh
go test ./...
go test -race ./...
go vet ./...
```

The current website is temporary and is included in the Go binary for now.
In the future, the website will be hosted separately from the API and will
no longer be included in the binary.

## Deployment

The GitHub workflow runs tests and builds Linux ARM64 binaries when a version
tag is pushed. It also checks that the server is running after deployment. If
you use a different port, set the GitHub variable `DROPLY_HEALTH_URL` to the
server's `/healthz` URL.

Keep a backup of the database and uploaded files before upgrading. Database
updates are applied automatically on startup. If you need to return to an
older version, restore the matching data backup as well.

Update `internal/web/VERSION` before releasing a new version.
