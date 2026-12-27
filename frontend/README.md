# Frontend

SvelteKit 2 / Svelte 5 single-page app for the Nerdy Link Manager. Static
output served by Caddy (see `Dockerfile` + `Caddyfile`), talking to the Go
backend API.

## Environment

- `PUBLIC_API_URL`: backend base URL, read at build time
  (e.g. `http://localhost:9001` or `https://lm.example.com`).

## Develop

```sh
npm install
PUBLIC_API_URL=http://localhost:8080 npm run dev
```

## Check and build

```sh
npm run check   # svelte-check (type + template diagnostics)
npm run build   # static output in build/
npm run preview
```
