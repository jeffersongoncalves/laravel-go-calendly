![Laravel Go Calendly](banners/laravel-go-calendly.png)

# Laravel Go Calendly

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-calendly?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-calendly/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-calendly/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-calendly/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-calendly?style=flat-square)](LICENSE.md)

Calendly API v2 client for [Laravel for Go](https://go.laravel.com): current user, event types, scheduled events and invitees, cancellations, available and busy times, webhook subscriptions and organization members.

Go port of [jeffersongoncalves/laravel-calendly](https://github.com/jeffersongoncalves/laravel-calendly). A refused call is a `*calendly.APIError` (the body's `message` or `title`, the status and the whole body) instead of a `null`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-calendly
```

```go
import "github.com/jeffersongoncalves/laravel-go-calendly"

laravel.Options{
	Packages: []laravel.Package{calendly.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `CALENDLY_TOKEN` | | Personal access token or OAuth token |
| `CALENDLY_TIMEOUT` | `8` | Request timeout in seconds |

## Usage

Listings take an owner, `calendly.User(uri)` or `calendly.Organization(uri)`, plus extra query params.

```go
c := calendly.From(r)

me, err := c.Me(r)
org := me["resource"].(map[string]any)["current_organization"].(string)

c.EventTypes(r, calendly.Organization(org), nil)
c.Events(r, calendly.Organization(org), url.Values{"status": {"active"}})
c.EventInvitees(r, "E1", nil)
c.CancelEvent(r, "E1", "Sick")

c.AvailableTimes(r, eventTypeURI, "2026-12-08T00:00:00Z", "2026-12-14T23:59:59Z")
c.UserBusyTimes(r, userURI, "2026-12-08T00:00:00Z", "2026-12-14T23:59:59Z")

c.CreateWebhook(r, "https://app.test/hooks/calendly", []string{"invitee.created", "invitee.canceled"}, org, "")
c.Webhooks(r, org, "organization", nil)
c.DeleteWebhook(r, "W1")

c.OrganizationMembers(r, org, nil)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
