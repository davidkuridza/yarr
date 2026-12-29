docker run -d --name yarr \
  --restart unless-stopped \
  -p 127.0.0.1:7070:7070 \
  -v /path/to/folder:/data \
  -e YARR_DB=/data/data.db \
  ghcr.io/davidkuridza/yarr:latest
