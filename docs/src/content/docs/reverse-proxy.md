---
title: Reverse proxy (TLS & rate limiting)
description: Front VersionGate with nginx for TLS termination and /update-check rate limiting.
---

VersionGate's HTTP server deliberately speaks plain HTTP (`:8888`). In
production, both **TLS termination** and **rate limiting** for the
unauthenticated `/update-check` endpoint belong at the reverse proxy
layer, per
[`specs/decisions/authentication.md`](https://github.com/manuelzzz/versiongate/blob/main/specs/decisions/authentication.md).

This guide uses `nginx:1.27-alpine`, which includes
`ngx_http_limit_req_module` out of the box — no third-party modules or
custom image builds required.

## 1. Create `nginx.conf`

Save the following config (verified with `nginx -t` on
`nginx:1.27-alpine`):

```nginx
limit_req_zone $binary_remote_addr zone=update_check:10m rate=10r/s;

server {
    listen 80;
    server_name versiongate.example.com;

    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    http2 on;
    server_name versiongate.example.com;

    ssl_certificate     /etc/nginx/certs/fullchain.pem;
    ssl_certificate_key /etc/nginx/certs/privkey.pem;
    ssl_protocols       TLSv1.2 TLSv1.3;

    proxy_set_header Host              $host;
    proxy_set_header X-Real-IP         $remote_addr;
    proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;

    # Rate limit the public, unauthenticated /update-check endpoint.
    location = /update-check {
        limit_req zone=update_check burst=20 nodelay;
        limit_req_status 429;
        proxy_pass http://server:8888;
    }

    location / {
        proxy_pass http://server:8888;
    }
}
```

Replace `versiongate.example.com` with your domain and adjust `rate` /
`burst` to match your expected mobile client traffic.

- All HTTP (`:80`) requests redirect permanently to HTTPS (`:443`).
- `Authorization: Bearer ...` headers are never logged by VersionGate
  itself; keep proxy access logs free of request headers and query
  strings if needed.
- `location = /update-check` returns `429 Too Many Requests` when a
  single client IP exceeds the configured burst/rate.

## 2. TLS certificates

Place your certificate and private key at `./certs/fullchain.pem` and
`./certs/privkey.pem`:

- **Production:** issue and renew certificates with
  [Certbot / Let's Encrypt](https://certbot.eff.org/) (or your cloud
  provider's certificate manager).
- **Local smoke testing:** generate a temporary self-signed certificate:

```bash
mkdir -p certs
openssl req -x509 -nodes -days 1 -newkey rsa:2048 \
  -keyout certs/privkey.pem \
  -out certs/fullchain.pem \
  -subj "/CN=versiongate.example.com"
```

## 3. Add nginx via a Compose override

Without editing the repository's `docker-compose.yml`, create
`docker-compose.proxy.yml`:

```yaml
services:
  server:
    # Stop publishing 8888 directly on the host — only nginx reaches it.
    ports: !reset []

  nginx:
    image: nginx:1.27-alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/conf.d/default.conf:ro
      - ./certs:/etc/nginx/certs:ro
    depends_on:
      - server
```

Start the stack with both files:

```bash
docker compose -f docker-compose.yml -f docker-compose.proxy.yml up -d
```

## 4. Verify

```bash
# Validate nginx configuration syntax
docker compose -f docker-compose.yml -f docker-compose.proxy.yml exec nginx nginx -t

# Confirm HTTP redirects to HTTPS (301)
curl -I http://versiongate.example.com/health

# Confirm HTTPS reaches VersionGate (200 OK)
curl -s https://versiongate.example.com/health
# {"status":"ok"}
```

To verify rate limiting, send a rapid burst of requests to
`/update-check` from a single host and confirm excess requests receive
HTTP `429`:

```bash
for i in $(seq 1 30); do
  curl -s -o /dev/null -w "%{http_code} " \
    "https://versiongate.example.com/update-check?application_identifier=demo-ios&version=1.0.0"
done
echo
```
