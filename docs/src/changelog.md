# Change Log

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/) and this
project adheres to [Semantic Versioning](https://semver.org/).

## UNRELEASED

### Fixed
#### WWW
- Fix user creation from the admin page
- Fix burger menu icon on mobile
- When performing a HTMX call and the session has expired, redirect to the login page
- When a session has expired and a user refreshes the page, redirect to the login page

#### Packaging and automation
- Fix a segfault happening when interrupting live development servers
- Do not prevent migrating an uninitialized database

### Changed
#### Feed
- Extend test coverage for entries and metadata parsed by `gofeed`
- Bump `gofeed` to v2

#### WWW
- Bump the Markdown rendering and syntax highlighting libraries

#### Packaging and automation
- Bump direct and transitive dependencies

## v0.8.0 - 2026-08-23

Release: [v0.8.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.8.0)

### Fixed
#### Documentation
- Workaround a mdBook limitation resulting in headings containing links not being shown in the table of contents
  - See [mdBook issue #3126 - Sidebar header navigation renders empty anchor when heading is a Markdown link](https://github.com/rust-lang/mdBook/issues/3126)

#### WWW
- Bookmark: do not display a tag icon if a bookmark has no tags
- Feed: re-render the list of entries when toggling an entry's read/unread status

### Added
#### Bookmark
- Add benchmarks for bulk bookmark creation (importing) and retrieval (exporting)

#### Feed
- Tag feed subscriptions

#### Taxonomy
- Add new domain package to manage tags

#### WWW
- Feed: bookmark an entry
- Feed: tag subscriptions
- Feed: Show subscription tags for each subscription entry
- Feed: edit, list, search and delete subscription tags
- Feed: extend full-text search to subscription aliases and tags

### Changed
#### Documentation
- Automatically expand and collapse the changelog page's headings in the sidebar when scrolling through the page

#### Packaging and automation
- Bump to Go 1.27
- Update direct and transitive dependencies
- Disable SQLFluff rule for excessive PostgreSQL logs (PG01)

#### Bookmarks
- Normalize tags using the new taxonomy domain package

#### Feed
- Normalize subscription tags using the new taxonomy domain package

#### WWW
- Feed: move entry actions to a dropdown menu
- Relocate tag management to a dedicated section and page
- Update tag counters to display the corresponding count of bookmarks and feed subscriptions

## v0.7.1 - 2026-08-16

Release: [v0.7.1](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.7.1)

### Security
- Bump GitHub Actions to their latest release, and pin them by SHA + version comment
- Enable Dependabot for GitHub Actions, Go modules, Node.js packages and the SQLFluff `uv` project

### Added
#### Packaging and automation
- Add root certificates for Let's Encrypt Generation Y certificate authorities YE and YR
- Setup GitHub Actions to store and reuse Docker cache mounts (NPM, Go)
- Setup GitHub Actions to build multi-platform Docker images (amd64, arm64)

#### Documentation
- Document related software: social bookmarking, feed aggregators

### Changed
#### Packaging and automation
- Bump golangci-lint
- Rework SQLFluff setup:
  - Pin with `pyproject.toml`
  - Install with `uv`, run with `uvx` and Python 3.14
  - Bump to v4.2.2
  - Silence new rule warnings for existing migrations with `noqa` comments
- Rework mdBook setup:
  - Bump to v0.5.4
  - Update configuration, remove deprecated and commented options
  - Switch to `lychee` to check documentation links

#### Documentation
- Document the Copywrite and Vulnerabilities GitHub Actions workflows
- Update the CI Workflow description, link how-to guides from each workflow section
- Update and reword conceptual, how-to and reference guides to match current tooling configuration
- Fix broken documentation links and reword the README
- Link the CI badge to its workflow run, add a badge for the GHCR Docker image

#### WWW
- Migrate the application from Bulma to Bootstrap 5
- Use the Nord color palettes
- Switch between light and dark themes

## v0.7.0 - 2026-07-26

Release: [v0.7.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.7.0)

### Security
- Update Chi HTTP middleware to read the remote client IP address from a header set by a reverse proxy
- Prevent the HTTP client used to fetch syndication feeds from performing requests to unroutable or blocked IP address ranges.
- Fully invalidate user sessions on logout and password change
- Periodically invalidate expired user sessions
- Rate-limit login attempts by resolved client IP and by user email
- Set the Secure and SameSite attributes for session cookies

### Fixed
#### Packaging and automation
- Add missing command-line flags to Make targets used for local development

#### Feeds
- Ensure each feed has a unique slug

### Added
#### Monitoring
- Expose Prometheus metrics for periodic feed synchronization tasks

### Changed
#### Packaging and automation
- Update direct and transitive dependencies

#### Bookmarks
- Improve test coverage for bookmark operations
- When attempting to add a bookmark for a URL that belongs to an existing bookmark, display a conflict resolution form

#### Feeds
- Improve test coverage for feed operations
- Bump gofeed to v1.4.0
- If a feed entry URL only consists in a relative path, attempt to build its full URL from the feed's base URL

#### User
- Refactor model validation for user creation and update
- Require a minimum password length (8 characters)

#### WWW
- Add helper to render a single named HTML template
- Add method to retrieve a given feed entry
- Use Alpine.js to show/hide navbar menus on hover
- Use HTMX to partially refresh the bookmarks list on:
    - Navigating result pages
    - Searching bookmarks
- Use HTMX to partially refresh the tag list page on:
    - Navigating result pages
    - Searching tags
- Use HTMX to partially refresh the feed list on:
    - Changing the `All / Read / Unread` filter
    - Toggling entry summaries
    - Marking all entries as read
    - Toggling an entry's read status
    - Navigating result pages
    - Searching entries
    - Selecting a given category
    - Selecting a given subscription
- Rework edition forms as modals:
    - Bookmark edition form
    - Bookmark tag edition form
    - Feed category edition form
    - Feed subscription edition form
- Homogenize edition form layout, use horizontal fields
- Rework deletion forms as modals
- Map domain errors to user-facing error messages

## v0.6.1 - 2026-04-23

Release: [v0.6.1](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.6.1)

### Security
- Replace custom Cross-Site Request Forgery (CSRF) helpers with Go 1.25's CSRF protection middleware
- Define a Content Security Policy for Web browsers to enforce
- Do not expose sensitive configuration keys as Docker `ENV` variables
- Require a non-empty HMAC key to be configured to generate session tokens
- Require a non-empty database password to be configured
- Ensure golang-migrate is using the pgx/v5 database driver

### Added
#### Monitoring
- Add a `/health` endpoint and Docker `HEALTHCHECK` command

#### WWW
- Add a JavaScript asset pipeline to the esbuild configuration

### Changed
#### Packaging and automation
- Build with Go 1.26
- Update direct and transitive dependencies
- Update all GitHub Actions
- Update golangci-lint

#### CLI
- Change monitoring server port to `8090`
- Let the monitoring server listen to all interfaces by default

#### WWW
- Extract Awesomplete tag completion as a JavaScript module
- Extract EasyMDE editor initialization as a JavaScript module
- Do not define Go templates that only contain a JavaScript script block
- Rework the base template to allow content pages to define an optional `scripts` template
- Rework Goldmark / Chroma usage to use CSS classes instead of outputting inline style information

## v0.6.0 - 2025-12-04

Release: [v0.6.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.6.0)

### Added
#### Feed
- Add display preferences
  - Filter displayed entries by reading status (all / read / unread)
  - Toggle entry summary visibility
- For each displayed entry, add a link to the corresponding subscription
- Collapse and expand subscription categories
- Set a timeout for scheduled synchronization tasks

#### WWW
- Add user preferences page
- Propagate request and task context to the Services and Repositories

#### Packaging and automation
- Add Make target to reindex the development database and refresh collation version
- Update .gitignore and .dockerignore to exclude JetBrains IDE configuration

### Changed
#### CLI
- Allow to migrate to a specific database schema version
- Simplify database migration logging

#### Feed
- Handle cases where an entry's publication and/or update date(s) are zero, and fall back to the current date/time

#### Packaging and automation
- Update direct and transitive dependencies
- Bump github.com/jaswdr/faker to v2.9.0
- Enable esbuild watch mode for live asset rebuilding
- Run assets pipeline and Go server concurrently to avoid live server interruptions

### Repository
- Document query and transaction helpers
- Cleanup SQL queries

#### WWW
- Indicate browsers that only a light theme is available
- Homogenize all forms to use horizontal fields
- Rework the feed subscription management page
- Rework the bookmarks tag management page

### Fixed
#### Feed
- If we fail to parse an XML feed due to invalid Unicode characters, filter them out and attempt to parse
  the feed again

#### WWW
- Fix `<time>` blocks in bookmark and feed list pages
- Use the same `plus` sign icon for bookmark and feed navbar menu items

## v0.5.1 - 2025-08-16

Release: [v0.5.1](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.5.1)

### Added
#### Documentation
- Add high-level roadmap using the Now / Next / Later format

#### WWW
- Add robots.txt route

### Changed
#### Packaging and automation
- Add Make targets to dump and restore the database
- Upgrade PostgreSQL to version 17
- Build with Go 1.25
- Update direct and transitive dependencies
- Switch to Debian 13 Trixie for the final image

#### WWW
- Resolve assets with Node 24 LTS
- Update Web manifest
- Update FontAwesome to 7.0.0
- Log view rendering errors
- Rework home view rendering
- Ensure services are initialized before starting the server
- Skip the user session middleware for static pages and assets

### Fixed
#### WWW
- Prevent feed entries containing long sequences of non-whitespace characters from overflowing
- Do not render feed entry text as Markdown
- Fix pagination for the one but last page


## v0.5.0 - 2025-06-01

Release: [v0.5.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.5.0)

### Security
- Bump `golang.org/x/crypto` to v0.35.0:
    - [Vulnerability Report: GO-2025-3487](https://pkg.go.dev/vuln/GO-2025-3487)
    - [CVE-2025-22869](https://www.cve.org/CVERecord?id=CVE-2025-22869)

### Added
#### Bookmarks
- Export as a JSON document

#### WWW
- Resolve and deploy frontend assets with NPM and esbuild

### Changed
#### WWW
- Log pagination errors as warnings
- Rewrite HTML templates and CSS with the Bulma framework
- Rework site navigation using navbar dropdowns
- Rework search forms
- Rework result pagination templates and helpers

#### Packaging and automation
- Build with Go 1.24
- Update CI workflow
- Update direct and transitive dependencies
- Run the `modernize` analyzer and apply fixes
- Bump golangci-lint to v2
- Setup golangci-lint to run additional linters

### Removed
#### Feed
- Remove unused `importing.Repository` type


## v0.4.3 - 2025-01-05

Release: [v0.4.3](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.4.3)

### Fixed
#### Feeds
- Ensure truncating entry descriptions does not result in invalid UTF-8 code points


## v0.4.2 - 2024-12-21

Release: [v0.4.2](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.4.2)

### Changed
#### Feeds
- When deleting a category or subscription, propagate the deletion to feeds with no remaining subscriptions

### Security
- Bump `golang/x/net` to v0.33.0:
    - [CVE-2024-45338](https://nvd.nist.gov/vuln/detail/CVE-2024-45338)
    - [Vulnerability in golang.org/x/net](https://groups.google.com/g/golang-announce/c/wSCRmFnNmPA/m/Lvcd0mRMAwAJ)


## v0.4.1 - 2024-12-14

Release: [v0.4.1](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.4.1)

### Security
- Bump `golang.org/x/crypto` to v0.31.0:
    - [CVE-2024-45337](https://nvd.nist.gov/vuln/detail/CVE-2024-45337)
    - [Vulnerability in golang.org/x/crypto](https://groups.google.com/g/golang-announce/c/-nPEi39gI4Q)


## v0.4.0 - 2024-12-10

Release: [v0.4.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.4.0)

### Added
#### Database
- Add PostgreSQL integration tests for feed operations

### Changed
#### Database
- Split PostgreSQL repository into dedicated domain repositories
- Update testcontainers configuration to use a tmpfs volume and disable WAL features to speed up integration tests

#### Feeds
- Update page title to display the subscription alias (if set) or the feed title
- Update listed entries to display the subscription alias (if set) or the feed title

#### WWW
- Relocate HTTP packages to `internal/http`
- Relocate version detection helpers to `internal/version`


## v0.3.1 - 2024-12-07

Release: [v0.3.1](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.3.1)

### Fixed
#### Feeds
- Fix HTML templates after renaming querying models


## v0.3.0 - 2024-12-07

Release: [v0.3.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.3.0)

### Added
#### Database
- Add dedicated tests for PostrgeSQL database migrations (up/down)

#### Documentation
- Add custom CSS to display wider content on large screens

#### Feeds
- For each entry in the list, display the title of the corresponding feed
- Save and display feed descriptions
- Extract keywords (significant terms) from entry content/description with TextRank
- Add full-text search based on feed and entry metadata
- Store and compare the hash (xxHash64) of the feed data to avoid unnecessary database upserts
- Document the feed polling and caching strategy
- Allow users to set an alias title for feed subscriptions

### Changed
#### CI
- Lint and format SQL files with SQLFluff
- Publish HTML documentation to GitHub Pages

#### Documentation
- Update documentation structure to follow the Diátaxis approach
- Disable mdBook file auto-creation
- Check for broken links with mdbook-linkcheck

#### www
- Update the home page
- Render HTTP 4xx errors as HTML views

### Fixed
#### Docker
- Install the `ca-certificates` package in the Docker image for TLS connections

#### Feeds
- Ensure entry publication and update dates are non-zero
- Ensure entry publication and update dates are not in the (far) future (limit: 2 days)
- In the subscription edit form, ensure the correct category is selected


## v0.2.0 - 2024-11-14

Release: [v0.2.0](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.2.0)

### Added
#### Feeds
- Subscribe to Atom and RSS feeds
- Categorize subscriptions
- Display subscriptions
- Periodically synchronize subscriptions
- Import existing subscriptions from OPML
- Export subscriptions

### Changed
#### Bookmarks
- Enforce CSRF validation for import and export forms

#### PostgreSQL
- Update repository helpers

#### Packaging & automation
- Build with Go 1.23
- Update direct and transitive dependencies


## v0.1.1 - 2024-01-26

Release: [v0.1.1](https://github.com/virtualtam/sparklemuffin/releases/tag/v0.1.1)

_Initial release_

### Added
#### Bookmarks
- Create and manage users of the application
- Create and manage bookmarks to Web pages (links)
- Display bookmarks and bookmark tags
- Import existing bookmarks
- Search bookmarks by keywords (full-text search)

#### Command-line & configuration
- Add a `sparklemuffin` root command to handle common program configuration
- Add a `createadmin` subcommand to create users with administrator privileges
- Add a `migrate` subcommand to manage database migrations
- Add a `run` subcommand to start all services
- Add a `version` subcommand to display the running version (featuring Git version information)
- Allow configuring services via:
    - application defaults
    - configuration file
    - command-line flags
    - environment variables

#### Observability
- Setup structured logging (formats: console, JSON)
- Expose Prometheus metrics:
    - Go runtime
    - HTTP requests
    - Application build and version information

#### Packaging & automation
- Package the application as a Docker container
- Provide Docker Compose configuration for:
    - local development
    - example usage
- Add mdBook documentation
- Add Make targets to:
    - run static analysis tools (linters)
    - run unitary tests
    - run integration tests
    - generate coverage reports
    - run live-reload development servers
    - build HTML documentation
- Add GitHub Actions workflows:
    - CI: build the application, run linters, run tests
    - Copywrite: ensure license headers are present in source files
    - Docker: build and publish Docker image to the GitHub Container Registry (GHCR)
