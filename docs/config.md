<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC-BY-SA-4.0
-->

# Configuration Reference

## File Location

The default configuration file location is `/etc/librario/config.json`,
but you can use the `--config` flag to specify a different location.

## Sections

The service expects a JSON file with the following main sections:

- `service`: General service configuration.
- `server`: HTTP server settings.
- `database`: PostgreSQL database configuration.
- `storage`: File storage configuration.
- `sources`: Book metadata source configuration.

### Service

The service section configures general service behavior:

```json
{
  "service": {
    "name": "librario",
    "baseURL": "https://api.librario.dev",
    "contact": "hello@librario.dev",
    "homepage": "https://sr.ht/~pagina394/librario/"
  }
}
```

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `name` | Service name | - | Yes |
| `baseURL` | Base URL for the API service | - | Yes |
| `contact` | Contact email address | - | Yes |
| `homepage` | Service homepage URL | - | Yes |

The `name`, `contact`, and `homepage` fields are used for generating the
user agent used when fetching book metadata from external sources, which
will look like this:

```
Mozilla/5.0 (compatible; {NAME}; {HOMEPAGE}; +{CONTACT}) librario/{VERSION}
```

As a good citizen of the internet, please configure these fields with
valid contact information. 

The `baseURL` field is only used to construct the URL for the cover
images right now.

## Server configuration

The server section configures the HTTP server:

```json
{
  "server": {
    "address": ":1984",
    "pid": "/var/run/librario/librario.pid",
    "readTimeout": "5s",
    "writeTimeout": "10s",
    "idleTimeout": "30s"
  }
}
```

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `address` | Server listen address | `:1984` | No |
| `pid` | Path to PID file | `/var/run/librario/librario.pid` | No |
| `readTimeout` | Read timeout duration | `5s` | No |
| `writeTimeout` | Write timeout duration | `10s` | No |
| `idleTimeout` | Idle timeout duration | `30s` | No |

## Database

The database section configures the PostgreSQL database connection:

```json
{
  "database": {
    "name": "librario",
    "host": "localhost",
    "port": 5432,
    "user": "librario_user",
    "maxConns": 25,
    "minConns": 5,
    "minIdleConns": 6,
    "maxConnLifetime": "1h",
    "maxConnIdleTime": "30m"
  }
}
```

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `name` | Database name | `librario` | No |
| `host` | Database host address | `localhost` | No |
| `port` | Database port | `5432` | No |
| `user` | Database user | - | Yes |
| `maxConns` | Maximum connection pool size | `25` | No |
| `minConns` | Minimum connection pool size | `5` | No |
| `minIdleConns` | Minimum idle connections | `6` | No |
| `maxConnLifetime` | Maximum connection lifetime | `1h` | No |
| `maxConnIdleTime` | Maximum idle time for connections | `30m` | No |

The database password is managed via `systemd-creds` and is not stored
in the configuration file. See the [Security](#security) section for
details.

## Storage

The storage section configures the file storage location:

```json
{
  "storage": {
    "path": "/srv/librario/data"
  }
}
```

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `path` | Path to data directory | `/srv/librario/data` | No |

The storage path must be readable and writable by the service, and is
only used to store book cover images right now.

## Sources

The sources section configures the external book metadata sources. Each
source can be enabled or disabled individually, and assigned a merge
priority where lower numbers take precedence.

All sources are initialized with their defaults even if omitted from
the configuration file.

```json
{
  "sources": {
    "hardcover": {
      "enabled": true,
      "priority": 1
    },
    "isbndb": {
      "enabled": true,
      "priority": 2,
      "baseURL": "https://api2.isbndb.com"
    },
    "googlebooks": {
      "enabled": true,
      "priority": 3
    },
    "goodreads": {
      "enabled": true,
      "priority": 4,
      "proxy": "https://proxy.example.com:7777"
    }
  }
}
```

### Hardcover

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `enabled` | Whether the source is active | `true` | No |
| `priority` | Merge priority (lower = higher priority) | `1` | No |

The API key is managed via `systemd-creds`. See [API Keys](#api-keys).

### ISBNDB

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `enabled` | Whether the source is active | `true` | No |
| `priority` | Merge priority (lower = higher priority) | `2` | No |
| `baseURL` | Base URL for the ISBNDB API | `https://api2.isbndb.com` | No |

The API key is managed via `systemd-creds`. See [API Keys](#api-keys).

### Google Books

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `enabled` | Whether the source is active | `true` | No |
| `priority` | Merge priority (lower = higher priority) | `3` | No |

The API key is managed via `systemd-creds`. See [API Keys](#api-keys).

### Goodreads

Goodreads does not require an API key. It uses a proxy for making
requests instead.

| Field | Description | Default | Required |
|-------|-------------|---------|----------|
| `enabled` | Whether the source is active | `true` | No |
| `priority` | Merge priority (lower = higher priority) | `4` | No |
| `proxy` | Proxy URL for Goodreads requests | - | No |

## Security

### TLS Configuration

TLS certificate and private key are managed using `systemd` and
`systemd-creds`. You must encrypt these credentials before starting the
service:

```bash
# Create a secure temporary directory.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Copy or generate your TLS certificate and key to the temporary directory.
cp '/path/to/your/cert.pem' "${TMPDIR}/cert.pem"
cp '/path/to/your/key.pem' "${TMPDIR}/key.pem"

# Encrypt the credentials using systemd-creds.
sudo systemd-creds encrypt "${TMPDIR}/cert.pem" '/etc/librario/credentials/cert.pem.creds'
sudo systemd-creds encrypt "${TMPDIR}/key.pem" '/etc/librario/credentials/key.pem.creds'

# Clean up temporary files.
rm -rf "${TMPDIR}"
```

In your `systemd` service file, load the credentials using:

```ini
[Service]
LoadCredentialEncrypted=librario-tlscertificate:/etc/librario/credentials/cert.pem.creds
LoadCredentialEncrypted=librario-tlskey:/etc/librario/credentials/key.pem.creds
```

### Database Password

The database password is managed using `systemd-creds`:

```bash
# Create a secure temporary directory.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Store your database password in the temporary directory.
printf 'your-secure-password' > "${TMPDIR}/db-password"

# Encrypt the password using systemd-creds.
sudo systemd-creds encrypt "${TMPDIR}/db-password" '/etc/librario/credentials/database-password.creds'

# Clean up temporary files.
rm -rf "${TMPDIR}"
```

In your `systemd` service file, load the database password using:

```ini
[Service]
LoadCredentialEncrypted=librario-database-password:/etc/librario/credentials/database-password.creds
```

### API Keys

The service uses API keys for accessing external book metadata sources.
Each key is only required if the corresponding source is enabled in the
[Sources](#sources) configuration. All keys are managed using
`systemd-creds`.

#### Service Key

The service key protects sensitive routes. The key is automatically
generated if not set and must:
- Be at least 64 characters long.
- Start with `librario_`.

To generate and securely store a custom service key:

```bash
# Create a secure temporary directory.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Generate the service key and store it in the temporary directory.
librarioctl generate-key > "${TMPDIR}/key"

# Encrypt the service key using systemd-creds.
sudo systemd-creds encrypt "${TMPDIR}/key" '/etc/librario/credentials/key.creds'

# Clean up temporary files.
rm -rf "${TMPDIR}"
```

In your `systemd` service file, load the service key using:

```ini
[Service]
LoadCredentialEncrypted=librario-key:/etc/librario/credentials/key.creds
```

#### Hardcover Key

The Hardcover API key is used to fetch book metadata from Hardcover.app:

```bash
# Create a secure temporary directory.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Store your Hardcover API key in the temporary directory.
printf 'your-hardcover-api-key' > "${TMPDIR}/hardcover"

# Encrypt the API key using systemd-creds.
sudo systemd-creds encrypt "${TMPDIR}/hardcover" '/etc/librario/credentials/hardcover.creds'

# Clean up temporary files.
rm -rf "${TMPDIR}"
```

In your `systemd` service file, load the Hardcover API key using:

```ini
[Service]
LoadCredentialEncrypted=librario-hardcover:/etc/librario/credentials/hardcover.creds
```

#### ISBNDB Key

The ISBNDB API key is used to fetch book metadata from ISBNDB:

```bash
# Create a secure temporary directory.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Store your ISBNDB API key in the temporary directory.
printf 'your-isbndb-api-key' > "${TMPDIR}/isbndb"

# Encrypt the API key using systemd-creds.
sudo systemd-creds encrypt "${TMPDIR}/isbndb" '/etc/librario/credentials/isbndb.creds'

# Clean up temporary files.
rm -rf "${TMPDIR}"
```

In your `systemd` service file, load the ISBNDB API key using:

```ini
[Service]
LoadCredentialEncrypted=librario-isbndb:/etc/librario/credentials/isbndb.creds
```

#### Google Books Key

The Google Books API key is used to fetch book metadata from, you
guessed it, Google Books:

```bash
# Create a secure temporary directory.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Store your Google Books API key in the temporary directory.
printf 'your-google-books-api-key' > "${TMPDIR}/google-books"

# Encrypt the API key using systemd-creds.
sudo systemd-creds encrypt "${TMPDIR}/google-books" '/etc/librario/credentials/google-books.creds'

# Clean up temporary files.
rm -rf "${TMPDIR}"
```

In your `systemd` service file, load the Google Books API key using:

```ini
[Service]
LoadCredentialEncrypted=librario-google-books:/etc/librario/credentials/google-books.creds
```

# Example configuration

A complete example configuration can be found at
[`../config/config.example.json`](../config/config.example.json).

You can also find example configuration files for:

- [`apparmor`](../config/apparmor/)
- [`nginx`](../config/nginx/)
- [`systemd`](../config/systemd/)
