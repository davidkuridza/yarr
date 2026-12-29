---
title: Docker
description: Run yarr in a Docker container with a persistent volume.
weight: 3
aliases: [/installation/command-line/]
---

The image is available on [GitHub Container Registry](https://github.com/davidkuridza/yarr/pkgs/container/yarr).

Pull the image from the registry:

{{< code "docker-pull.sh" >}}

Run the container:

{{< code "docker-run.sh" >}}

The database is stored in the volume `yarr-data`.

The image sets `YARR_ADDR=0.0.0.0:7070` and `YARR_DB=/data/yarr.db`.
Add [command-line options]({{< relref "/configuration/options" >}}) after the image name or as `YARR_*` environment variables (`-e`); both override these defaults.

## Docker Compose with SQLite

To run yarr with SQLite, use a `docker-compose.yml` file:

{{< code "docker-compose-sqlite.yml" >}}

Start the service:

{{< code "docker-compose-up.sh" >}}

## Docker Compose with PostgreSQL

To run yarr with PostgreSQL, use a `docker-compose.yml` file:

{{< code "docker-compose.yml" >}}

Start the services:

{{< code "docker-compose-up.sh" >}}
