# Beans web UI

To use the app, [install Beans](../README.md#installation) and run `beans-serve` in your project. The server includes the compiled UI. You don’t need a separate frontend process unless you’re developing the app.

## Develop with live reload

Follow the [mise setup instructions](../README.md#building-from-source), then run this from the repository root:

```sh
mise run dev
```

This runs setup automatically and uses `watchexec` for Go live reload. Open [localhost:5173](http://localhost:5173/). Vite proxies `/api` requests and WebSocket subscriptions to the Go server on port `22880`. Set `VITE_PORT` and `BEANS_PORT` to change those ports. Running the server in this checkout opens the repository’s own beans.

To work against sample data instead, start an installed `beans-serve --port 22880` in a separate project initialized with `beans init`. In another terminal, run `mise run dev:frontend` from the Beans repository root. This starts only Vite and doesn’t need `watchexec`.

## Build and test

- **Production:** `mise build` at the repository root builds the UI and embeds it in `beans-serve`. Running `pnpm build` in `frontend/` produces static files in `build/` but does not update an existing server binary.
- **GraphQL:** edit the [schema](../internal/graph/schema.graphqls) or [operations](src/lib/graphql/operations.graphql), then run `mise codegen` at the root. Don’t edit generated types directly.
- **Frontend:** run `pnpm check`, `pnpm lint` and `pnpm test:unit --run` in `frontend/`.
- **Browser tests:** install Chromium with `pnpm exec playwright install chromium` in `frontend/`, then run `mise test:e2e` at the root. The [fixtures](e2e/fixtures.ts) start isolated servers with temporary data.
