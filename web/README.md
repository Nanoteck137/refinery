# Refinery web

SvelteKit frontend for Refinery.

## Development

```bash
npm install
npm run dev
```

The API address defaults to the current origin. Set `PUBLIC_API_ADDRESS` to
point at a separate backend during development.

## API client

The typed client in `src/lib/api` is generated from the Go handlers:

```bash
cd ..
just gen
```

Do not edit generated files by hand.

## Build

```bash
npm run build
```

The static build is served by the backend when `web` is set in `config.toml`.
