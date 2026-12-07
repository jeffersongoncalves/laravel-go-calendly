package calendly_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-calendly"
)

const org = "https://api.calendly.com/organizations/O1"

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{calendly.New()}}, laraveltest.Env(map[string]string{
		"CALENDLY_TOKEN": "tok",
	}))
	return client, httpclienttest.New(client)
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestCallsTheAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"collection": []any{}}))
	ctx := client.Context()
	c := calendly.From(ctx)
	if _, err := c.Events(ctx, calendly.Organization(org), url.Values{"status": {"active"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CancelEvent(ctx, "E1", "Sick"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CreateWebhook(ctx, "https://app.test/hook", []string{"invitee.created"}, org, ""); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteWebhook(ctx, "W1"); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.calendly.com/scheduled_events?organization=https%3A%2F%2Fapi.calendly.com%2Forganizations%2FO1&status=active" ||
		sent[0].Header.Get("Authorization") != "Bearer tok" {
		t.Errorf("events = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].URL != "https://api.calendly.com/scheduled_events/E1/cancellation" || !sameJSON(sent[1].Body, `{"reason":"Sick"}`) {
		t.Errorf("cancel = %s %s", sent[1].URL, sent[1].Body)
	}
	if !sameJSON(sent[2].Body, `{"url":"https://app.test/hook","events":["invitee.created"],"organization":"`+org+`","scope":"organization"}`) {
		t.Errorf("webhook = %s", sent[2].Body)
	}
	if sent[3].Method != "DELETE" {
		t.Errorf("delete = %s", sent[3].Method)
	}
}

func TestReportsErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"title": "Resource Not Found", "message": "The server could not find the requested resource."}).WithStatus(404))
	ctx := client.Context()
	var apiErr *calendly.APIError
	if _, err := calendly.From(ctx).Event(ctx, "nope"); !errors.As(err, &apiErr) || apiErr.Status != 404 ||
		apiErr.Message != "The server could not find the requested resource." {
		t.Errorf("event = %v", err)
	}
}
