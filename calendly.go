// Package calendly is a Calendly API v2 client for Laravel for Go: current user, event types,
// scheduled events and invitees, cancellations, available and busy times, webhook subscriptions
// and organization members.
package calendly

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// APIError is a refused call: message (or title), the HTTP status and the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "calendly: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// Token is CALENDLY_TOKEN, a personal access token or OAuth token.
	Token string
	// Timeout is CALENDLY_TIMEOUT (seconds), default 8.
	Timeout time.Duration
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{Timeout: 8 * time.Second, BaseURL: "https://api.calendly.com"}
}

// Owner is who a listing is for: a user URI or an organization URI.
type Owner struct{ key, uri string }

// User is a listing for a user URI.
func User(uri string) Owner { return Owner{"user", uri} }

// Organization is a listing for an organization URI.
func Organization(uri string) Owner { return Owner{"organization", uri} }

// Calendly is the API client.
type Calendly struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Calendly {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Calendly{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Calendly { return &Calendly{config: cfg} }

// Register reads CALENDLY_*.
func (c *Calendly) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("CALENDLY_TOKEN", "")
	cfg.Timeout = time.Duration(env.Int("CALENDLY_TIMEOUT", 8)) * time.Second
	for _, fn := range c.configure {
		fn(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Calendly { return laravel.ServicesOf[*Calendly](ctx) }

func (c *Calendly) http() *httpclient.Client {
	h := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Timeout(c.config.Timeout).AcceptJSON()
	if c.config.Token != "" {
		h = h.Token(c.config.Token)
	}
	return h
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Calendly API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["message"].(string); ok {
			e.Message = m
		} else if m, ok := body["title"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

// Get reads a path.
func (c *Calendly) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(c.http().Query(query).Get(ctx, path))
}

// Post writes to a path.
func (c *Calendly) Post(ctx context.Context, path string, body any) (Result, error) {
	return decode(c.http().JSON(body).Post(ctx, path))
}

// Delete deletes at a path.
func (c *Calendly) Delete(ctx context.Context, path string) (Result, error) {
	return decode(c.http().Delete(ctx, path))
}

func with(params url.Values, pairs ...string) url.Values {
	q := url.Values{}
	for k, v := range params {
		q[k] = v
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		q.Set(pairs[i], pairs[i+1])
	}
	return q
}

// Me returns the token's user.
func (c *Calendly) Me(ctx context.Context) (Result, error) { return c.Get(ctx, "/users/me", nil) }

// EventTypes lists an owner's event types. Params: count, page_token, sort, active...
func (c *Calendly) EventTypes(ctx context.Context, owner Owner, params url.Values) (Result, error) {
	return c.Get(ctx, "/event_types", with(params, owner.key, owner.uri))
}

// EventType returns one event type.
func (c *Calendly) EventType(ctx context.Context, uuid string) (Result, error) {
	return c.Get(ctx, "/event_types/"+uuid, nil)
}

// Events lists an owner's scheduled events. Params: status, min_start_time, max_start_time...
func (c *Calendly) Events(ctx context.Context, owner Owner, params url.Values) (Result, error) {
	return c.Get(ctx, "/scheduled_events", with(params, owner.key, owner.uri))
}

// Event returns one scheduled event.
func (c *Calendly) Event(ctx context.Context, uuid string) (Result, error) {
	return c.Get(ctx, "/scheduled_events/"+uuid, nil)
}

// CancelEvent cancels a scheduled event ("" reason for none).
func (c *Calendly) CancelEvent(ctx context.Context, uuid, reason string) (Result, error) {
	body := map[string]string{}
	if reason != "" {
		body["reason"] = reason
	}
	return c.Post(ctx, "/scheduled_events/"+uuid+"/cancellation", body)
}

// EventInvitees lists a scheduled event's invitees.
func (c *Calendly) EventInvitees(ctx context.Context, uuid string, params url.Values) (Result, error) {
	return c.Get(ctx, "/scheduled_events/"+uuid+"/invitees", params)
}

// AvailableTimes returns the open slots of an event type (URI) between two ISO 8601 times (at
// most 7 days apart).
func (c *Calendly) AvailableTimes(ctx context.Context, eventType, startTime, endTime string) (Result, error) {
	return c.Get(ctx, "/event_type_available_times", url.Values{"event_type": {eventType}, "start_time": {startTime}, "end_time": {endTime}})
}

// UserBusyTimes returns a user's busy times.
func (c *Calendly) UserBusyTimes(ctx context.Context, user, startTime, endTime string) (Result, error) {
	return c.Get(ctx, "/user_busy_times", url.Values{"user": {user}, "start_time": {startTime}, "end_time": {endTime}})
}

// Webhooks lists webhook subscriptions; scope is organization or user (then pass user in params).
func (c *Calendly) Webhooks(ctx context.Context, organization, scope string, params url.Values) (Result, error) {
	return c.Get(ctx, "/webhook_subscriptions", with(params, "organization", organization, "scope", scope))
}

// CreateWebhook subscribes url to events (invitee.created, invitee.canceled...); a non-empty
// user scopes it to that user.
func (c *Calendly) CreateWebhook(ctx context.Context, url string, events []string, organization, user string) (Result, error) {
	body := map[string]any{"url": url, "events": events, "organization": organization, "scope": "organization"}
	if user != "" {
		body["scope"] = "user"
		body["user"] = user
	}
	return c.Post(ctx, "/webhook_subscriptions", body)
}

// DeleteWebhook deletes a webhook subscription.
func (c *Calendly) DeleteWebhook(ctx context.Context, uuid string) error {
	_, err := c.Delete(ctx, "/webhook_subscriptions/"+uuid)
	return err
}

// OrganizationMembers lists an organization's memberships.
func (c *Calendly) OrganizationMembers(ctx context.Context, organization string, params url.Values) (Result, error) {
	return c.Get(ctx, "/organization_memberships", with(params, "organization", organization))
}
