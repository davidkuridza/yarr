---
title: Storage
description: Where your data is stored.
weight: 4
---

yarr stores all data in a SQLite database.
Its path is set by the `-db` flag (or the `YARR_DB` environment variable).
The image stores the data in `/data/yarr.db`, which the [Docker examples]({{< relref "/installation/docker" >}}) keep in the `yarr-data` volume.

The command below creates a `yarr` container.
If you already have one, remove it first with `docker rm -f yarr`.
A new database location starts empty.

A custom path must be on a volume, or the data is lost when the container is removed.
yarr runs as user with `id=1000` and `gid=1000`, keep the database under `/data`, or give its folder to that user.
To keep the database in a folder on the host, do something like this:

{{< code "storage-sqlite.sh" >}}

SQLite support is backed by the `mattn/go-sqlite3` driver.
The file path accepts the [connection string arguments](https://pkg.go.dev/github.com/mattn/go-sqlite3#readme-connection-string) of that driver.
When no arguments are given, yarr applies the defaults `_journal=WAL&_sync=NORMAL&_busy_timeout=5000&cache=shared&_txlock=immediate`.
If you pass your own arguments, they replace the defaults entirely.
