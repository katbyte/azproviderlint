// Package things stands in for a generated SDK client.
package things

import (
	"context"
	"net/http"
)

type Client struct{}

func (Client) send(method string) error { return nil }

func (c Client) Update(ctx context.Context, id string, payload any) error {
	return c.send(http.MethodPatch)
}

func (c Client) UpdateThenPoll(ctx context.Context, id string, payload any) error {
	return c.Update(ctx, id, payload)
}

func (c Client) UpdateTags(ctx context.Context, id string, tags any) error {
	return c.send("PATCH")
}

func (c Client) CreateOrUpdateThenPoll(ctx context.Context, id string, payload any) error {
	return c.send(http.MethodPut)
}

func (c Client) Get(ctx context.Context, id string) error { return c.send(http.MethodGet) }
