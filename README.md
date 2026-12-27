# Nerdy Link Manager

A self-hostable, lightweight, and flexible personal link manager built with Go and Svelte.

![presentation GIF](./assets/showcase.gif)

## Features

- Link management: create, edit, delete, and open links
- Folder organization: create/rename/delete folders and move links between folders
- Drag and drop: reorder links and folders on the grid, move links into folders (and back)
- Bulk selection: shift/ctrl-click ranges with move and delete actions
- Health checker: background or on-demand link checks with dead-link filtering
- Stats: click counts, top links and a per-day activity window
- Bookmarks: Netscape HTML import (dedup-aware) plus HTML and JSON export
- Theming: background color, three dashboard layouts, optional wallpaper with blur/dim and a sampled accent color
- Fast search: fuzzy search across all links with quick open
- Custom icons: automatic favicon detection with optional custom icon upload
- Keyboard shortcuts: global hotkeys, remappable and synced to the account
- Authentication: JWT-based auth and protected API endpoints
- Lightweight and simple: minimal dependencies, easy to self-host

## Installation / Configuration

The project ships with a guided installer script that builds and runs the full stack (backend + frontend) using Podman.

### Quick start

From the repository root:

```bash
chmod +x run.sh
./run.sh
```

The script will:
1. Request sudo rights (needed for host setup depending on your environment).
2. Ensure Podman is installed.
3. Load configuration from a `.env` file located at the repository root (`./.env`).
   - If `./.env` does not exist, the script will offer to create it interactively.
4. Detect a first run (database not found) and require initial admin credentials.
5. Build the backend and frontend container images.
6. Create a Podman pod (ports + persistent volume) and start both containers.

### Environment variables

The installer uses `./.env` (repository root). You can either:
- let `run.sh` create it interactively, or
- create it manually before running the script.

Required:
- `PUBLIC_API_URL` (used at frontend build time, e.g. `https://lm.example.com`)
- `JWT_SECRET` (backend JWT signing secret)

Required on first run only (when the database does not exist yet):
- `INITIAL_ADMIN_EMAIL`
- `INITIAL_ADMIN_PASSWORD`

Optional (with defaults):
- `FRONTEND_PORT` (default: `20301`)
- `BACKEND_PORT` (default: `9001`)
- `DATA_DIR` (default: `./backend/data`, mounted as `/data` in the pod)
- `DB_PATH` (default: `/data/nerdy_link_manager.db`)
- `MIGRATIONS_AUTO_APPLY` (default: `true`; set to `false` to apply migrations by hand)

Backend-only, set in the backend container env (e.g. `./.nerdy-lm-backend.env` written by
the installer):
- `CORS_ORIGINS` (default: `*`; comma-separated list of allowed origins, e.g.
  `https://lm.example.com`)

After installation, the dashboard is available on:
- `http://localhost:$FRONTEND_PORT`

> [!IMPORTANT]
> Don't forget to change your password in the UI after the app is deployed.

## Database

Schema migrations are embedded in the backend binary and applied automatically on startup, one transaction per migration, with a log line per file. Upgrading an install whose migrations were applied by hand (or by the former migrate CLI) works automatically on first boot: already-applied migrations are detected and recorded, not re-run.

With `MIGRATIONS_AUTO_APPLY=false` the backend writes nothing: pending migrations are listed in the logs and must be applied by hand.

### Backups

Run the backend binary with the `backup` argument to write a consistent snapshot of the database to `backups/nerdy_link_manager-<timestamp>.db` under the data directory (e.g. `podman exec nerdy-lm-backend ./app backup`). The 7 most recent backups are kept, and running it while the server is up is safe.

Note: files in `DATA_DIR` (custom wallpapers, icons) live outside the database and are not included in the backup.
