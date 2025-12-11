<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC0-1.0
-->

# Contribution Guidelines

Thank you for your interest in improving **Librario**! We're a very
small team that builds everything in the open, and we rely on the help
of people like you to make it even better.

## Understanding How We Work

There are a number of things to understand when thinking about
contributing to Librario.

- **Small core team** The core development team for the project is small
  with only one developer at the moment. The team's top priorities right
  now are building the core blocks of the service, as well as guiding
  the project's overall direction.
- **Prioritized contributions** To help us to manage our limited
  resources, we encourage starting by checking the relevant repository
  labels for issues that are marked as
  [help-wanted(https://todo.sr.ht/~pagina394/librario?search=status%3Aopen%20label%3A%22help-wanted%22)
  or
  [good-first-issue](https://todo.sr.ht/~pagina394/librario?search=status%3Aopen+label%3A%22good-first-issue%22).

### Communication Channels

- **Mailing List**: For submitting patches, use [the mailing
  list](https://lists.sr.ht/~pagina394/librario-devel).
- **Issue Tracker**: To suggest new prompts or report issues, head to
  [the issue tracker](https://todo.sr.ht/~pagina394/librario).

## Contributing

There are many ways to get involved. Here are some other ideas:

- **Documentation** Improve existing documentation or help to identify
  areas that need improvement.
- **Issue triage** Assist with categorizing new issues, reproduce
  reported bugs, test fixes, and find duplicates. A high-quality,
  validated issue list helps the core team stay on top of things.
- **Testing** Expand the test suites by writing new test cases and/or
  improving existing ones.
- **Code** Fix bugs, implement new features (see the sections below),
  and improve code quality.

### Issues

Sensitive security-related issues should be reported to
[security@pagina394.com](mailto:security@pagina394.com). See [our
security policy](SECURITY.md) for details.

Bug reports and feature suggestions must use descriptive and concise
titles and be submitted via [our issue
tracker](https://todo.sr.ht/~pagina394/librario).

Please use the search function to make sure that you are not submitting
duplicates, and that a similar report or request has not already been
resolved or rejected.

### Submitting Code Changes

- **Features** Please do not work on major features and ideas without
  first creating an issue for discussion. We are a small team, and are
  unlikely to be able to pick these up as quickly as you might prefer.
- **Smaller fixes** If you are fixing a bug, please [send a patch to the
  mailing list](https://lists.sr.ht/~pagina394/librario-devel). Ensure
  that your changes include passing tests, adhere to our coding style,
  and that the patch references the issue it resolves.
- **Testing** New features should also come with additional tests to
  ensure they work as expected, and don't break existing code.

### Patches

Adhere to the following rules when sending your patch:

- **Keep it small**: Avoid changing too many things at once.
- **Individual patches**: One patch per issue, please.
- **Commit messages**: Take a moment to write meaningful commit
  messages. [Drew DeVault's post on
  this](https://drewdevault.com/2019/02/25/Using-git-with-discipline.html#the-basics-writing-good-commit-messages)
  is a good read.
- **Quality assurance**: [Review your spelling and
  grammar](https://languagetool.org/).
- **Testing**: Write tests and ensure your changes do not break any
  existing functionality.
- **Documentation**: Update or write documentation as needed.
- **Coding style**: Maintain the style of the codebase in your
  contributions.
- **Dependencies**: Avoid adding new dependencies to the project. If you
  still need to add one and have a good reason to, don't forget to
  update [LICENSE-3rdparty.csv](LICENSE-3rdparty.csv).
- **Changelog**: Update the `Unreleased` section of
  [CHANGELOG.md](CHANGELOG.md).

Remember to sign-off on your commits by running `git commit --signoff`
before pushing. To understand what this means, read [the Linux Kernel
Developer's Certificate of
Origin](https://www.kernel.org/doc/html/latest/process/submitting-patches.html#sign-your-work-the-developer-s-certificate-of-origin).

## License

The work in this repository complies with [the REUSE
specification](https://reuse.software/spec-3.3/). While [the default
license is AGPL-3.0-only](LICENSE.md), individual files may be licensed
differently.

Unless otherwise noted, by contributing to this project you agree to
license your contributions under these licenses.

## Attribution

These contribution guidelines are based on the [Mastodon contributing
guidelines](https://github.com/mastodon/.github/blob/main/CONTRIBUTING.md).
