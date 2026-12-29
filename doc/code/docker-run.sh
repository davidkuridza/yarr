docker run -d --name yarr \
  --restart unless-stopped \
  -p 127.0.0.1:7070:7070 \
  -v yarr-data:/data \
  ghcr.io/davidkuridza/yarr:latest
