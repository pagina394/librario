limit_req_zone $binary_remote_addr zone=librario_api:10m rate=10r/s;

upstream librario_backend {
  server 127.0.0.1:1984;
  keepalive 32;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;

    server_name api.example.com;

    access_log /var/log/nginx/librario.access.log main buffer=512k flush=1m;
    error_log /var/log/nginx/librario.error.log warn;

    ssl_certificate /etc/nginx/ssl/api.example.com.crt;
    ssl_certificate_key /etc/nginx/ssl/api.example.com.key;
    ssl_trusted_certificate /etc/nginx/ssl/ca.cer;

    location / {
        limit_req zone=librario_api burst=5 nodelay;

        proxy_pass https://librario_backend;

        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_buffering on;
        proxy_buffers 8 16k;
        proxy_buffer_size 16k;

        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;

        proxy_redirect off;
        proxy_http_version 1.1;
    }

    location /v1/meta/ {
        limit_req zone=librario_api burst=5 nodelay;

        proxy_cache off;

        proxy_pass https://librario_backend;

        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_buffering on;
        proxy_buffers 8 16k;
        proxy_buffer_size 16k;

        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;

        proxy_redirect off;
        proxy_http_version 1.1;
    }
}

server {
  listen 80 reuseport;
  listen [::]:80 reuseport;
  server_name api.example.com;

  location / {
    return 301 https://$server_name$request_uri;
  }
}
