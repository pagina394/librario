<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC-BY-SA-4.0
-->

# Using the Service

This document explains how to use **Librario**, both as a user consuming
packages and as an administrator managing the service.

## For Users

### Searching for a book

You can search for a book using the ISBN-10 or ISBN-13 identifiers. For
example, to search for the book _The Hitchhiker's Guide to the Galaxy_:

```bash
curl \
  --silent \
  --header 'Authorization: Bearer your-api-key' \
  --header 'Content-Type: application/json' \
  'https://api.example.com/v1/book/9781649375803'
```

Using the ASIN identifier is not supported at this time.

## For Administrators

### Monitoring usage

#### Check service health

```bash
curl \
  --silent \
  --header 'Authorization: Bearer your-api-key' \
  --header 'Content-Type: application/json' \
  'https://api.example.com/meta/health'
```

### Common tasks

#### Service management

```bash
# Start the service.
sudo systemctl start librario

# Stop the service.
sudo systemctl stop librario

# Restart the service.
sudo systemctl restart librario

# View service status.
sudo systemctl status librario
```

#### Log Management

```bash
# View service logs.
sudo journalctl -u 'librario'

# Follow logs in real-time.
sudo journalctl -u 'librario' -f

# View logs since last boot.
sudo journalctl -u 'librario' -b
```

#### Cache management

Assuming you're using NGINX as your reverse proxy and using our example
configuration, you can clear the NGINX cache as follows:

```bash
sudo rm -rf '/var/cache/nginx/librario_cache/*'
sudo systemctl reload nginx
```

#### Backup management

Back up your PostgreSQL database and cover image storage regularly to
prevent data loss.

**Back up the database:**

```bash
# Create a backup of the PostgreSQL database.
sudo -u postgres pg_dump librario > librario_backup_$(date +%Y%m%d_%H%M%S).sql

# Restore from backup if needed.
sudo -u postgres psql librario < librario_backup_20250107_120000.sql
```

**Back up cover images:**

```bash
# Create a backup of the storage directory.
# The default path is /srv/librario/data - adjust if you use a different path.
sudo tar -czf librario_storage_backup_$(date +%Y%m%d_%H%M%S).tar.gz /srv/librario/data

# Restore from backup if needed.
sudo tar -xzf librario_storage_backup_20250107_120000.tar.gz -C /
```

> [!NOTE]
> You'd probably want to automate this process with a `systemd` timer
> or a cron job, but that's beyond the scope of this document.
