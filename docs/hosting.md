<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC-BY-SA-4.0
-->

# Hosting the Service

This document provides instructions for hosting the **Librario** service
on a production server.

## System requirements

- Linux server with `systemd`. This guide was written with [openSUSE
  Tumbleweed](https://www.opensuse.org/) in mind, but any Linux
  distribution with `systemd` should work.
- NGINX, Caddy, or another reverse proxy.
- PostgreSQL 18 or later.
- Go 1.25 or later, `make`, and `scdoc`.
- Root access or sudo privileges.

While not required, `apparmor` is recommended for extra security.

## Installation

**1. Create the system user and directories:**

```bash
# Create the system user.
useradd -r -s '/sbin/nologin' -U 'librario'

# Create the required directories.
sudo mkdir -p '/etc/librario/credentials'
sudo mkdir -p '/var/run/librario'
sudo mkdir -p '/srv/librario/data'
sudo mkdir -p '/var/cache/nginx/librario_cache'

# Set proper ownership and permissions.
sudo chown -R 'librario:librario' '/etc/librario'
sudo chown -R 'librario:librario' '/var/run/librario'
sudo chown -R 'librario:librario' '/srv/librario'
sudo chown -R 'root:root' '/var/cache/nginx/librario_cache'
sudo chmod 750 '/etc/librario'
sudo chmod 750 '/var/run/librario'
sudo chmod 750 '/srv/librario'
```

**2. Build and install the service:**

```bash
# Clone the repository.
git clone 'https://git.sr.ht/~pagina394/librario'
cd 'librario'

# Build the service.
make

# Install the service.
sudo make install
```

**3. Configure the TLS certificate:**

The service requires a valid TLS certificate to work, so you'll need to
obtain and manage SSL/TLS certificates before proceeding with this step.

> **Important**: This documentation doesn't cover certificate
> acquisition and management. You should set up an automated
> certificate management solution such as:
>
> - [`lego`](https://go-acme.github.io/lego/)
> - [`certbot`](https://certbot.eff.org)
> - [`acme.sh`](https://github.com/acmesh-official/acme.sh)

Once you have your certificates:

```bash
# Generate a temporary directory for handling secrets.
TMPDIR="$(mktemp -d -p /dev/shm)"
chmod 700 "${TMPDIR}"

# Copy your TLS certificates.
cp '/path/to/your/cert.pem' "${TMPDIR}/cert.pem"
cp '/path/to/your/key.pem' "${TMPDIR}/key.pem"

# Encrypt the certificates using systemd-creds.
sudo systemd-creds encrypt \
  "${TMPDIR}/cert.pem" \
  '/etc/librario/credentials/librario-tlscertificate'
sudo systemd-creds encrypt \
  "${TMPDIR}/key.pem" \
  '/etc/librario/credentials/librario-tlskey'
```

**4. Generate and configure a service API key:**

The service is protected by an API key, so you will need to generate
one that fit the requirements.

The key must:
- Be at least 64 characters long.
- Start with `librario_`.

If you don't care about keeping the key for whatever reason, skip this
step as the service will generate a random every time it starts.

```bash
# Generate the API key.
sudo librarioctl generate-key > "${TMPDIR}/key"

# Encrypt the API key.
sudo systemd-creds encrypt \
  "${TMPDIR}/key" \
  '/etc/librario/credentials/librario-key'

# Clean up.
rm -rf "${TMPDIR}"
```

**5. Configure the service:**

Create a `config.json` file in `/etc/librario` with your configuration.
You can find an example configuration file at
[`../config/config.example.json`](../config/config.example.json) and a
configuration reference at [`config.md`](config.md).

Edit the file and replace the placeholders with your values.

**6. Install the `apparmor` profile:**

This step is optional, but implementing `apparmor` significantly
enhances your server's security through mandatory access control. 

- It restricts the service to only necessary system resources.
- It prevents unauthorized file system access.
- It helps mitigate damage from potential security breaches.
- It provides an additional layer of defense-in-depth.

If your system has `apparmor` available, and openSUSE Tumbleweed does,
follow these steps:

```bash
# First, verify AppArmor is available and running.
sudo aa-status

# Copy AppArmor profile.
sudo cp \
  '/usr/local/share/librario/apparmor/usr.local.bin.librarioctl' \
  '/etc/apparmor.d/'

# Load the profile.
sudo apparmor_parser -r '/etc/apparmor.d/usr.local.bin.librarioctl'

# Verify the profile is loaded.
sudo aa-status | grep 'librario'
```

If you choose not to use `apparmor`, you should implement SELinux
policies instead, if at all possible.

But keep in mind that those aren't substitutes for security measures such as:
- Strict filesystem permissions.
- Comprehensive system auditing.
- Network access controls.

Security is all about layers, after all.

**7. Configure NGINX:**

While the service can be accessed over HTTPS directly, it is recommended
to use a reverse proxy such as NGINX or Caddy. Features such as caching,
rate limiting, and other security features are easier to implement with
a reverse proxy, and aren't implemented directly in the service.

To set up NGINX as a reverse proxy, follow these steps:

```bash
# Copy the NGINX configuration example.
sudo cp \
  '/usr/local/share/librario/nginx/pkg.example.com' \
  '/etc/nginx/vhosts.d/api.example.com'

# Edit the configuration file.
sudo vim '/etc/nginx/vhosts.d/api.example.com'

# Test and reload NGINX.
sudo nginx -t
sudo systemctl reload nginx
```

**8. Configure PostgreSQL:**

The service requires a PostgreSQL 18 database to store its data.

Configuring PostgreSQL itself for production is beyond the scope of this
document, but you can create an user and database using the `psql`
command.

```sql
# Create the database user.
CREATE USER librario WITH PASSWORD 'your-strong-password';

# Create the database.
CREATE DATABASE librario;

# Grant privileges to the user.
GRANT ALL PRIVILEGES ON DATABASE librario TO librario;
ALTER DATABASE librario OWNER TO librario;
```

**9. Install and start the `systemd` service:**

```bash
# Copy the systemd service file.
sudo cp \
  '/usr/local/share/librario/systemd/librario.service' \
  '/etc/systemd/system/'

# Reload systemd.
sudo systemctl daemon-reload

# Enable and start the service.
sudo systemctl enable librario
sudo systemctl start librario
```

## Verification

**1. Check service status:**

```bash
sudo systemctl status librario
```

**2. Check logs:**

```bash
sudo journalctl -u librario
```

**3. Test the API:**

```bash
curl \
  --silent \
  --header 'Authorization: Bearer your-api-key' \
  'https://api.example.com/meta/health'
```

## Security considerations

1. Ensure all directories have proper permissions (750 or more
   restrictive).
2. Regularly update TLS certificates.
3. Monitor logs for unauthorized access attempts.
4. Keep the system, the server, and Go updated.
5. Consider implementing additional network security measures (firewall
   rules, fail2ban, etc.).

## FAQ

**1. What should I backup?**

Everything, really, but the most important would be:

   - **Database**
   - **Storage**: `/srv/librario`
   - **Configuration**: `/etc/librario/config.json`
   - **Credentials**: `/etc/librario/credentials`

**2. A new version is out. How do I upgrade the service?**

```bash
# Clone the repository.
git clone 'https://git.sr.ht/~pagina394/librario'
cd 'librario'

# Switch to latest stable version.
git checkout 'v{{VERSION}}'

# Build the service.
make

# Install the service again.
sudo make install

# Restart the service.
sudo systemctl restart librario
```

**3. Where are my logs? How do I set up a log rotation policy?**

The service uses `systemd`'s journal for logging. Configure `journald`
according to your retention needs.

**4. The service won't start. What can I do?**

Most issues can be found in the logs. Try:

```bash
journalctl -u librario -n 50
```
