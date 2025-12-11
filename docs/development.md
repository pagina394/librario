<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC-BY-SA-4.0
-->

# Development

This document provides technical guidance for developers who want to
contribute code to **Librario**. It complements the
[../CONTRIBUTING.md](../CONTRIBUTING.md) file by focusing specifically
on the technical aspects of development.

Before you begin, please review the
[../CONTRIBUTING.md](../CONTRIBUTING.md) file to understand the overall
contribution guidelines and our code of conduct.

## Table of Contents

1. [Development Environment](#development-environment-setup)
2. [Building and Testing](#building-and-testing)
3. [Contribution Workflow](#contribution-workflow)
4. [Coding Standards](#coding-standards)
5. [Documentation](#documentation)
6. [License Compliance](#license-compliance)

## Development Environment

### Prerequisites

- Go 1.25 or above
- make
- scdoc
- PostgreSQL 18 or later

### Setting up your environment

1. Clone the repository locally:
```bash
git clone 'https://git.sr.ht/~pagina394/librario'
cd 'librario'
```

2. Create a development configuration file:
```bash
mkdir -p '.dev'
cp 'config/dev-config.example.json' '.dev/config.json'
```

3. Edit the `.dev/config.json` file to set appropriate development
   values. You'll want to edit the following fields:

   - `server.pid`
   - `database.name`
   - `database.host`
   - `database.user`
   - `database.port`
   - `storage.path`

You may also want to edit the other fields, but that's optional.

### Creating a self-signed certificate for development

Since **Librario** requires TLS, you'll need to generate a self-signed
certificate for local development:

```bash
openssl req \
  -x509 \
  -newkey 'rsa:4096' \
  -keyout '.dev/librario-tlskey' \
  -out '.dev/librario-tlscertificate' \
  -days 365 \
  -nodes \
  -subj '/CN=localhost'
```

## Building and Testing

### Building the project

To build the project locally, run:

```bash
make
```

This will compile the binary to `build/librarioctl`.

For development, it's best to use the `development` target with your
development configuration in `.dev`:

```bash
make development
```

By default, this will start the service on `https://localhost:8080`, but
you can change this in the `.dev/config.json` file by modifying the
`server.address` field. You'll need to accept the self-signed
certificate warning.

> [!NOTE]
> If you modify the server address, you may also want to modify the
> `service.baseURL` field.

### Running tests

To run the entire test suite:

```bash
make test
```

To run specific tests:

```bash
make test/unit
make test/integration
make test/security
```

For unit test output with coverage information:

```bash
make test/unit/coverage
```

## Contribution Workflow

As said before, review the [../CONTRIBUTING.md](../CONTRIBUTING.md) file
to understand the overall contribution guidelines and our code of
conduct.

### Creating a feature or fix

1. Ensure there's an issue for your work:
   - Check [existing
     issues](https://todo.sr.ht/~pagina394/librario) first.
   - If none exists, create one clearly describing the bug or feature.

2. Make your changes, following [the coding standards](style-guide.md).

3. Write tests for your changes.

4. Update documentation if necessary.

5. Update the `Unreleased` section of the
   [../CHANGELOG.md](../CHANGELOG.md) file.

6. Commit everything.

### Submitting patches

1. With everything ready, send your patches to [the librario-devel
   mailing list](https://lists.sr.ht/~pagina394/librario-devel).

```bash
git send-email --to="~pagina394/librario-devel@lists.sr.ht" HEAD^
```

2. In your patch description:
   - Clearly describe the changes.
   - Reference the issue it resolves.
   - Note any breaking changes or migration steps.

3. Wait for code review feedback and address any comments.

## Coding Standards

### Go code style

We like to follow both the Uber and Google Go coding standards, with a
preference for the Uber one when they conflict with each other, and we
expect your contribution to do the same.

- [Uber style guide](https://github.com/uber-go/guide/blob/master/style.md).
- [Google style guide](https://google.github.io/styleguide/go/)

We also have [our own style guide document](style-guide.md) with some
extra guidelines, which you can find in the
[style-guide.md](style-guide.md) file.

### Dependencies

As mentioned in the [../CONTRIBUTING.md](../CONTRIBUTING.md) file, avoid
adding new dependencies unless absolutely necessary.

If you need to add a new dependency:

1. Ensure it's well-maintained and widely used.
2. Check its license for compatibility.
3. Update the [../LICENSE-3rdparty.csv](../LICENSE-3rdparty.csv) file.
4. Run `make tidy` to update the `go.mod` and `go.sum` files.

## Documentation

Project documentation is stored in the `docs/` directory:

- `hosting.md`: Instructions for deploying the service.
- `config.md`: Configuration reference.
- `using.md`: Usage instructions.
- `development.md`: Development instructions.

When updating features or APIs, make corresponding updates to the
documentation. If adding new configuration options, update `config.md`
accordingly.

## License Compliance

Remember that all code must comply with [the REUSE
specification](https://reuse.software/spec-3.3/). The default license is
[AGPL-3.0-only](../LICENSE.md).

Ensure each new file needs the appropriate license header. You can use
the `reuse` tool to help with this:

```bash
pipx install reuse
make lint/licenses
```

---

Thank you for contributing to **Librario**! Your efforts help make this
project better for everyone.
