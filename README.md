# local_cdn_go — Local OTA Bundle Server for Re.Pack v5

A lightweight Go server that serves React Native JS bundles and module chunks to clients using **[Re.Pack](https://re-pack.dev/) v5** module federation / code-splitting. Useful for testing OTA-style bundle delivery locally before deploying to a real CDN.

## Features

- **High-performance static serving** with [Fiber v2](https://gofiber.io/) (prefork enabled)
- **API-key authentication** via `Authorization` header (raw key or `Bearer` scheme)
- **Brotli/Gzip compression** and byte-range support for partial downloads
- Correct `Content-Type` handling for `.bundle` / `.js` / `.json` files
- Manifest endpoint (`/manifest`) with `must-revalidate` caching, so clients always pick up new bundle versions
- Request logging with latency per request

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/` | Health check |
| GET | `/coip-mobile/*` | Serve bundle/chunk files |
| GET | `/manifest` | Bundle version manifest (no-cache) |

## Setup

```bash
# 1. Create .env
echo "KEY_AUTH=your-secret-key" > .env

# 2. Place your Re.Pack output bundles in ./coip-mobile/

# 3. Run
go run main.go
# Server listens on :3000
```

Client request example:

```bash
curl -H "Authorization: Bearer your-secret-key" \
  http://localhost:3000/coip-mobile/index.bundle
```

## Why

Re.Pack v5 supports loading JS chunks from a remote server, but iterating against a production CDN is slow. This server replicates the CDN contract (auth, caching, content types, byte ranges) on localhost so the full bundle-loading flow can be tested end-to-end during development.

## Known limitations / TODO

- [ ] CORS config currently allows all origins with credentials — tighten before any non-local use
- [ ] Manifest path should be configurable via env
- [ ] Add checksum/signature verification for bundles
