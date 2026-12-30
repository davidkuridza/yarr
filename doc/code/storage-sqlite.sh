docker run --rm --user 0 --entrypoint chown \
  -v /path/to/folder:/data \
  ghcr.io/davidkuridza/yarr:latest -R 1000:1000 /data

docker run -d --name yarr \
  --restart unless-stopped \
  -p 127.0.0.1:7070:7070 \
  -v /path/to/folder:/data \
  -e YARR_DB=/data/data.db \
  ghcr.io/davidkuridza/yarr:latest
