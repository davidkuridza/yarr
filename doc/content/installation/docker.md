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
yarr runs as user 1000, so a folder mounted instead of the volume must exist and belong to that user, see [Storage]({{< relref "/configuration/storage" >}}) for details.

The image sets `YARR_ADDR=0.0.0.0:7070` and `YARR_DB=/data/yarr.db`.
To open yarr by a name other than `localhost`, set `YARR_HOSTS`, see [Host names]({{< relref "/configuration/network" >}}#host-names).
Add [command-line options]({{< relref "/configuration/options" >}}) after the image name or as `YARR_*` environment variables (`-e`); both override these defaults.

## Docker Compose

To run yarr with Docker Compose, use a `docker-compose.yml` file:

{{< code "docker-compose.yml" >}}

Start the service:

{{< code "docker-compose-up.sh" >}}
