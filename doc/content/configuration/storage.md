---
title: Storage
description: How to store your data with SQLite or PostgreSQL.
weight: 4
---

yarr stores all data in a database. You can choose between SQLite and
PostgreSQL by setting the `-db` flag (or the `YARR_DB` environment variable).

The commands below create a `yarr` container.
If you already have one, remove it first with `docker rm -f yarr`.
A new database location starts empty.

## SQLite

SQLite is the default and is used when the `-db` value is an ordinary file path.
The image stores the data in `/data/yarr.db`, which the [Docker examples]({{< relref "/installation/docker" >}}) keep in the `yarr-data` volume.

A custom path must be on a volume, or the data is lost when the container is removed.
To keep the database in a folder on the host:

{{< code "storage-sqlite.sh" >}}

SQLite support is backed by the `mattn/go-sqlite3` driver. The file path accepts
the [connection string arguments](https://pkg.go.dev/github.com/mattn/go-sqlite3#readme-connection-string)
of that driver. When no arguments are given, yarr applies the defaults
`_journal=WAL&_sync=NORMAL&_busy_timeout=5000&cache=shared`. If you pass your
own arguments, they replace the defaults entirely.

## PostgreSQL

PostgreSQL is enabled when the `-db` value is a connection string that starts
with `postgres://` or `postgresql://`.

{{< code "storage-postgres.sh" >}}

The database must already exist; yarr creates and updates the tables
automatically on startup.

PostgreSQL support is backed by the `lib/pq` driver. The connection string
supports URI parameters. For a full list of options, see the
[lib/pq connection configuration](https://pkg.go.dev/github.com/lib/pq#Config).
