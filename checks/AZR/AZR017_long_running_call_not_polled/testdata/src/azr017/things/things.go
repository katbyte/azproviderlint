// Package things stands in for a generated SDK client.
package things

import "context"

type Client struct{}

type Result struct {
	Poller     Poller
	StatusCode int
}

type Poller struct{}

func (Poller) PollUntilDone(ctx context.Context) error { return nil }

// NewPoller stands in for a poller the provider writes itself.
func NewPoller(check func() bool) Poller { return Poller{} }

func (Client) Get(ctx context.Context, id string) (Result, error) { return Result{}, nil }

func (Client) CreateOrUpdate(ctx context.Context, id string, payload any) (Result, error) {
	return Result{}, nil
}

func (Client) CreateOrUpdateThenPoll(ctx context.Context, id string, payload any) error { return nil }

func (*Client) Delete(ctx context.Context, id string) (Result, error) { return Result{}, nil }

func (*Client) DeleteThenPoll(ctx context.Context, id string) error { return nil }

// an operation that is done when it returns has the one method
func (Client) Update(ctx context.Context, id string, payload any) (Result, error) {
	return Result{}, nil
}

// a field of the name is not a method
type Odd struct{ StartThenPoll bool }

func (Odd) Start() {}
