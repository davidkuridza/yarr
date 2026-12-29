docker run -d --name yarr \
  --restart unless-stopped \
  -p 7070:7070 \
  -e YARR_AUTH=alice:secret \
  -v yarr-data:/data \
  ghcr.io/davidkuridza/yarr:latest
