---
title: Options
description: Command line flags and their environment variable equivalents.
weight: 3
---

The server accepts options as command line arguments and/or environment variables.
A command line flag takes precedence over its environment variable.

| Flag    | Environment variable | Description                                                                 |
| ------- | -------------------- | --------------------------------------------------------------------------- |
| `-addr` | `YARR_ADDR`          | Address to run the server on (default `127.0.0.1:7070`)                     |
| `-base` | `YARR_BASE`          | Base path of the service URL                                                |
| `-db`   | `YARR_DB`            | Storage file path                                                           |
| `-host` | `YARR_HOSTS`         | Host names to answer to, see [Network]({{< relref "network" >}}#host-names) |

## HTTPS and authentication

yarr serves over plain HTTP only and has no login.
Use a [reverse proxy]({{< relref "network" >}}#reverse-proxy) in front of it for HTTPS and a password.
Without HTTPS, the password travels in clear text.
