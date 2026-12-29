---
title: Network
description: Where the server listens and who can reach it.
weight: 6
---

The server listens on all interfaces (`YARR_ADDR=0.0.0.0:7070`) inside the container.
To access it from the outside, publish `127.0.0.1:7070:7070`.

It is recommended to set a password if you leave out `127.0.0.1:`:

{{< code "docker-addr-wildcard.sh" >}}

`-addr` also accepts a Unix socket (`unix:/path`), but a proxy on the host usually cannot connect to a socket the container creates.

## Reverse proxy

yarr serves over plain HTTP only, use a reverse proxy for HTTPS.

The proxy must pass the original `Host` header, including the port.
Otherwise, logging in and making changes over plain HTTP fail with `403 Forbidden`.

A proxy that serves HTTPS must also send `X-Forwarded-Proto: https`.
Otherwise the login cookie is not marked `Secure`, and the browser sends it over plain HTTP too.

With nginx, set the headers yourself.
The example listens on plain HTTP, replace `listen 80` with `listen 443 ssl` and add a certificate to serve HTTPS.
Use `$http_host` for `Host`, because `$host` drops the port:

{{< code "reverse-proxy-nginx.conf" >}}

Caddy passes these headers by default, and serves a public domain name over HTTPS:

{{< code "reverse-proxy-caddy.conf" >}}
