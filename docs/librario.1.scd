librarioctl(1)

# NAME

librarioctl - control the HTTP server for the *Librario* service

# SYNOPSIS

*librarioctl* [OPTIONS]

# DESCRIPTION

*librarioctl* is a control application for the *Librario* service, which
provides a book metadata aggregation API.

The control application can be used to start and stop the server, and generate
API keys.

# OPTIONS

*-h*, *--help*
	Show help message and quit.

*-v*, *--version*
	Show version number and quit.

# COMMANDS

*start* [OPTIONS]
	Starts the server using the configuration specified with *--config*.

	Options are:

	*-c*, *--config* <FILE>
		Path to the configuration file. Defaults to _/etc/librario/config.json_.

*stop* [OPTIONS]
	Stops a running server instance.

	Options are:

	*-c*, *--config* <FILE>
		Path to the configuration file. Defaults to _/etc/librario/config.json_.

*generate-key*
	Generate a valid API key for protecting sensitive routes.

# CONFIGURATION

The configuration file is a JSON file with the following main sections:

- *service*: General service configuration.
- *server*: HTTP server settings.
- *database*: Database configuration.
- *storage*: Storage configuration.

See *librario*(5) for detailed configuration file documentation.

# EXIT STATUS

*0*
	Success.

*1*
	Unknown error.

*2*
	Output error.

*3*
	Usage error.

*4*
	Interrupted.

*5*
	Configuration error.

*6*
	Database error.

*7*
	Server error.

*8*
	Filesystem error.

*9*
	Network error.

*10*
	Authentication error.

*11*
	Validation error.

# EXAMPLES

*Example 1. Start the server:*
	$ librarioctl start --config '/etc/librario/config.json'

*Example 2. Stop the server:*
	$ librarioctl stop --config '/etc/librario/config.json'

*Example 3. Generate an API key:*
	$ librarioctl generate-key

# SECURITY

Credentials are managed using systemd-creds and must be set up before starting
the service. See *librario*(5) for details.

# SEE ALSO

*librario*(5), *systemd-creds*(1)

# AUTHORS

Maintained by The Página 394 Team <hello@pagina394.com>.
