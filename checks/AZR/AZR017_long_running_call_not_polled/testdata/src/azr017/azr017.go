package azr017

import (
	"context"

	"azr017/things"
)

type clients struct{ Things *things.Client }

func create(ctx context.Context, client things.Client, id string) error {
	if _, err := client.CreateOrUpdate(ctx, id, nil); err != nil { // want `CreateOrUpdate returns before the operation is done - use CreateOrUpdateThenPoll, which waits for it`
		return err
	}

	if err := client.CreateOrUpdateThenPoll(ctx, id, nil); err != nil {
		return err
	}

	// done when it returns
	if _, err := client.Update(ctx, id, nil); err != nil {
		return err
	}

	_, err := client.Get(ctx, id)

	return err
}

func remove(ctx context.Context, all clients, id string) error {
	// polled by hand is still not the form that waits
	future, err := all.Things.Delete(ctx, id) // want `Delete returns before the operation is done - use DeleteThenPoll, which waits for it`
	if err != nil {
		return err
	}
	_ = future.Poller

	return all.Things.DeleteThenPoll(ctx, id)
}

func odd() {
	things.Odd{}.Start()
}
