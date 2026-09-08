<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC0-1.0
-->

# Librario

> [!IMPORTANT]  
> We just spent months rewriting the database, which changed the API, so
> the extractors are currently broken. Check tag `v0.0.1` if you want a
> working version of the project.

![A screenshot of an example JSON output from the Librario
API.](.assets/json-screenshot.png "Librario output")

**Librario**, a play on the word *librarian*, is a simple book metadata
aggregation API written in Go. It fetches information about books from
multiple sources, merges everything intelligently, and then saves it all
to a PostgreSQL database for future lookups.

**The service currently supports:**

- ISBNDB.
- Google Books.
- Hardcover.
- Goodreads.

You can think of **Librario** as a data source, or a knowledgeable
companion that can provide comprehensive book information for online
booksellers, libraries, book-related startups, bookworms, and more.

## Installation

### From Source

First install the dependencies:

- Go 1.26 or above.
- make.
- [scdoc](https://git.sr.ht/~sircmpwn/scdoc).
- [libvips](https://github.com/libvips/libvips).

Clone the repository, switch to the latest tagged release, `v0.0.1`,
then compile and install:

```bash
git clone 'https://git.sr.ht/~pagina394/librario'
cd 'librario'
git checkout v0.0.1
make
sudo make install
```

The `install` target assumes you're on Linux.

## Usage

- [Installation guide](docs/hosting.md)
- [Usage instructions](docs/using.md)

You can find more documentation in the [docs/ directory](docs/).

## Contributing

Anyone can help make **librario** better. Check out [the contribution
guidelines](CONTRIBUTING.md) and [the development
instructions](docs/development.md) for more information.

---

The work in this repository complies with [the REUSE
specification](https://reuse.software/spec-3.3/). While [the default
license is AGPL-3.0-only](LICENSE.md), individual files may be licensed
differently.

Please see the individual files for details and [the LICENSES
directory](LICENSES/) for a full list of licenses used in this
repository.
