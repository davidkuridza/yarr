docker run -d --name yarr \
  --restart unless-stopped \
  -p 127.0.0.1:7070:7070 \
  -e YARR_DB='postgres://user:password@host:port/dbname?sslmode=disable' \
  ghcr.io/davidkuridza/yarr:latest
