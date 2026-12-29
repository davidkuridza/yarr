hash=$(openssl passwd -apr1) && printf 'alice:%s\n' "$hash" | sudo tee /etc/nginx/yarr.htpasswd
