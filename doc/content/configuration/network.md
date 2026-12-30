---
title: Network
description: Where the server listens and who can reach it.
weight: 6
---

The server listens on all interfaces (`YARR_ADDR=0.0.0.0:7070`) inside the container.
To access it from the outside, publish `127.0.0.1:7070:7070`.

`-addr` also accepts a Unix socket (`unix:/path`), but a proxy on the host usually cannot connect to a socket the container creates.

## Authentication

yarr has no login of its own, anyone who can reach its port can read and change everything.
To require a password, set it at a [reverse proxy](#reverse-proxy) and keep the port published on `127.0.0.1`.
Other users of the host, and containers on the same Docker network, can reach yarr without going through the proxy.

## Reverse proxy

yarr serves over plain HTTP only, use a reverse proxy for HTTPS and authentication.
Both examples below ask for a password with HTTP Basic auth.

The proxy must send yarr the `Host` that the browser uses, including the port.
Otherwise, making changes over plain HTTP can fail with `403 Forbidden`.

With nginx, set your own hostname, so that a `Host` made up by a client never reaches yarr.
Replace the hostname and certificate paths with your own, and add the port to the hostname if it is not 443 (`yarr.example.com:8443`):

{{< code "reverse-proxy-nginx.conf" >}}

Create the password file with below command:

{{< code "reverse-proxy-htpasswd.sh" >}}

Caddy passes the header by default, and serves a public domain name over HTTPS.
The example needs Caddy 2.8 or later.
Replace the `<password-hash>` placeholder with the output of `caddy hash-password`:

{{< code "reverse-proxy-caddy.conf" >}}
