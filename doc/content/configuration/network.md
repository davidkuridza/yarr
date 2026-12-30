---
title: Network
description: Where the server listens and who can reach it.
weight: 6
---

The server listens on all interfaces (`YARR_ADDR=0.0.0.0:7070`) inside the container.
To access it from the outside, publish `127.0.0.1:7070:7070`.

`-addr` also accepts a Unix socket (`unix:/path`), but a proxy on the host usually cannot connect to a socket the container creates.

## Host names

yarr answers when it is opened as `localhost`, by an IP address, by the host name in `-addr`,
or by a name listed in `-host` (`YARR_HOSTS`, comma separated).
List plain host names, without a scheme, path or wildcard.
Any other name gets `403 Forbidden`, so that a website cannot point its own name at yarr and read your feeds.

List every other name you use: the public name of a reverse proxy, a name like `mymac.local`,
a Tailscale name, or the container name when another container calls `http://yarr:7070`.
With Docker, add it to `docker run`:

```sh
-e YARR_HOSTS=yarr.example.com,mymac.local
```

Or to the service in `docker-compose.yml`:

```yaml
environment:
  YARR_HOSTS: yarr.example.com,mymac.local
```

## Authentication

yarr has no login of its own, anyone who can reach its port can read and change everything.
To require a password, set it at a [reverse proxy](#reverse-proxy) and keep the port published on `127.0.0.1`.
Other users of the host, and containers on the same Docker network, can reach yarr without going through the proxy.

## Reverse proxy

yarr serves over plain HTTP only, use a reverse proxy for HTTPS and authentication.
Both examples below ask for a password with HTTP Basic auth.

The proxy must send yarr the `Host` that the browser uses, including the port.
Otherwise, making changes over plain HTTP can fail with `403 Forbidden`.
List that name in `YARR_HOSTS` too, or every request gets `403 Forbidden`, see [Host names](#host-names).

With nginx, set your own hostname, so that a `Host` made up by a client never reaches yarr.
Replace the hostname and certificate paths with your own, and add the port to the hostname if it is not 443 (`yarr.example.com:8443`):

{{< code "reverse-proxy-nginx.conf" >}}

Create the password file with below command:

{{< code "reverse-proxy-htpasswd.sh" >}}

Caddy passes the header by default, and serves a public domain name over HTTPS.
The example needs Caddy 2.8 or later.
Replace the `<password-hash>` placeholder with the output of `caddy hash-password`:

{{< code "reverse-proxy-caddy.conf" >}}
