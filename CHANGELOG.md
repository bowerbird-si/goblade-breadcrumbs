# Changelog

All notable changes are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0` before bumping to `goblade-breadcrumbs v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- Define trails with parents, before and after hooks, custom data, and typed errors.
- Render Bootstrap 4 and 5, Bulma, Foundation 6, Materialize, Tailwind, UIkit, and JSON-LD views.
- Use Laravel for Go route names and parameters in Go code and Blade templates.
- Replay all 207 fixtures from diglactic/laravel-breadcrumbs 10.1.0.
