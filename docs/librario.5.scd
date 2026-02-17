librario(5)

# NAME

librario - configuration file format for the *Librario* service

# DESCRIPTION

The *Librario* service uses a JSON configuration file to define its behavior.
This manual page describes the configuration file format and available options.

The default configuration file location is _/etc/librario/config.json_.

# FILE FORMAT

The configuration file is a JSON document with five main sections:

- *service*: General service configuration.
- *server*: HTTP server settings.
- *database*: PostgreSQL database configuration.
- *storage*: File storage configuration.
- *sources*: Book metadata source configuration.

# SECTIONS

## SERVICE SECTION

The service section configures general service behavior:

```
{
  "service": {
    "name": "librario",
    "baseURL": "https://api.librario.dev",
    "contact": "hello@librario.dev",
    "homepage": "https://sr.ht/~pagina394/librario/"
  }
}
```

The following fields are available:

*name*
	Service name. Required.

*baseURL*
	Base URL for the service API. Required.

*contact*
	Contact email address for the service administrator. Required.

*homepage*
	Service homepage URL. Required.

## SERVER SECTION

The server section configures the HTTP server:

```
{
  "server": {
    "address": "127.0.0.1:1984",
    "pid": "/var/run/librario/librario.pid",
    "readTimeout": "5s",
    "writeTimeout": "10s",
    "idleTimeout": "30s"
  }
}
```

The following fields are available:

*address*
	Server listen address and port. Optional. Defaults to _:1984_.

*pid*
	Path to PID file. Optional. Defaults to _/var/run/librario/librario.pid_.

*readTimeout*
	Maximum duration for reading the entire request. Optional. Defaults to _5s_.

*writeTimeout*
	Maximum duration before timing out writes of the response. Optional. Defaults
	to _10s_.

*idleTimeout*
	Maximum amount of time to wait for the next request. Optional. Defaults to
	_30s_.

## DATABASE SECTION

The database section configures the _PostgreSQL_ database:

```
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

The following fields are available:

*name*
	Database name. Optional. Defaults to _librario_.

*host*
	Database host address. Optional. Defaults to _localhost_.

*port*
	Database port. Optional. Defaults to _5432_.

*user*
	Database user. Required.

*maxConns*
	Maximum size of the connection pool. Optional. Defaults to _25_.

*minConns*
	Minimum size of the connection pool. Optional. Defaults to _5_.

*minIdleConns*
	Minimum number of idle connections in the pool. Optional. Defaults to _6_.

*maxConnLifetime*
	Duration since creation after which a connection will be automatically
	closed. Optional. Defaults to _1h_.

*maxConnIdleTime*
	Duration after which an idle connection will be automatically closed by the
	health check. Optional. Defaults to _30m_.

The database password is managed using _systemd-creds_ and is not stored in the
configuration file.

## STORAGE SECTION

The storage section configures file storage:

```
{
  "storage": {
    "path": "/srv/librario/data"
  }
}
```

The following fields are available:

*path*
	Path to the data directory. Optional. Defaults to _/srv/librario/data_.

The service validates the storage path is readable and writable on startup.

## SOURCES SECTION

The sources section configures the external book metadata sources. Each
source can be enabled or disabled individually and assigned a merge priority
where lower numbers take precedence.

All sources are initialized with their defaults even if omitted from the
configuration file.

```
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

All sources accept the following fields:

*enabled*
	Whether the source is active. Optional. Defaults to _true_.

*priority*
	Merge priority where lower numbers take precedence. Optional. Default
	priorities are: Hardcover (_1_), ISBNDB (_2_), Google Books (_3_),
	Goodreads (_4_).

ISBNDB accepts an additional field:

*baseURL*
	Base URL for the ISBNDB API. Optional. Defaults to
	_https://api2.isbndb.com_.

Goodreads accepts an additional field and does not require an API key:

*proxy*
	Proxy URL for Goodreads requests. Optional.

Hardcover, ISBNDB, and Google Books require API keys when enabled, managed
using _systemd-creds_.

# SECURITY

## TLS configuration

TLS certificates are managed using _systemd-creds_. Before starting the service,
encrypt your certificates:

```
systemd-creds encrypt --name=librario-tlscertificate \
	/path/to/certificate.pem /etc/librario/credentials/tlscertificate.cred

systemd-creds encrypt --name=librario-tlskey \
	/path/to/key.pem /etc/librario/credentials/tlskey.cred
```

## Database password

The database password is managed using _systemd-creds_:

```
systemd-creds encrypt --name=librario-database-password \
	- /etc/librario/credentials/database-password.cred
```

## API keys

The service uses API keys for accessing external book metadata sources. Each
key is only required if the corresponding source is enabled in the sources
configuration.

*Service key*
	Internal API key for protecting sensitive routes. If not provided, the
	service generates one automatically. Must be at least 64 characters long
	and start with _librario\__ prefix.

*Hardcover API key*
	API key for accessing the Hardcover.app API. Required if the Hardcover
	source is enabled.

*ISBNDB API key*
	API key for accessing the ISBNDB API. Required if the ISBNDB source is
	enabled.

*Google Books API key*
	API key for accessing the Google Books API. Required if the Google Books
	source is enabled.

All API keys are managed using _systemd-creds_:

```
systemd-creds encrypt --name=librario-key \
	- /etc/librario/credentials/key.cred

systemd-creds encrypt --name=librario-hardcover \
	- /etc/librario/credentials/hardcover.cred

systemd-creds encrypt --name=librario-isbndb \
	- /etc/librario/credentials/isbndb.cred

systemd-creds encrypt --name=librario-google-books \
	- /etc/librario/credentials/google-books.cred
```

# FILES

*/etc/librario/config.json*
	Default configuration file location.

*/etc/librario/credentials/*
	Directory containing encrypted credentials.

*/srv/librario/data/*
	Data storage directory.

*/var/run/librario/*
	Runtime files directory.

# EXAMPLES

Minimal configuration:

```
{
  "service": {
    "contact": "admin@example.com",
    "homepage": "https://sr.ht/~example/librario/"
  },
  "database": {
    "user": "librario_user"
  }
}
```

Complete configuration with all options:

```
{
  "service": {
    "name": "librario",
    "baseURL": "https://api.example.com",
    "contact": "admin@example.com",
    "homepage": "https://sr.ht/~example/librario/"
  },
  "server": {
    "address": "127.0.0.1:1984",
    "pid": "/var/run/librario/librario.pid",
    "readTimeout": "5s",
    "writeTimeout": "10s",
    "idleTimeout": "30s"
  },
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
  },
  "storage": {
    "path": "/srv/librario/data"
  },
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
      "priority": 4
    }
  }
}
```

# SEE ALSO

*librarioctl*(1), *systemd-creds*(1)

# AUTHORS

Maintained by The Página 394 Team <hello@pagina394.com>.
