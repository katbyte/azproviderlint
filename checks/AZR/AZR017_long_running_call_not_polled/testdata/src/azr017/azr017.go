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

	if err := future.Poller.PollUntilDone(ctx); err != nil {
		return err
	}

	return all.Things.DeleteThenPoll(ctx, id)
}

// the form that waits gives back only an error, so a call whose response is read cannot be swapped for it
func retried(ctx context.Context, client things.Client, id string) error {
	// polled by hand, then the variable is given something else
	resp, err := client.CreateOrUpdate(ctx, id, nil) // want `CreateOrUpdate returns before the operation is done - use CreateOrUpdateThenPoll, which waits for it`
	if err != nil {
		return err
	}
	_ = resp.Poller.PollUntilDone(ctx)

	resp, err = client.CreateOrUpdate(ctx, id, nil)
	if err != nil {
		if resp.StatusCode == 400 {
			return nil
		}

		return err
	}

	return resp.Poller.PollUntilDone(ctx)
}

// the SDK's wait will not do here, so the provider waits with a poller of its own
func ownWait(ctx context.Context, client things.Client, id string) error {
	if _, err := client.CreateOrUpdate(ctx, id, nil); err != nil {
		return err
	}

	poller := things.NewPoller(func() bool { return true })

	return poller.PollUntilDone(ctx)
}

func odd() {
	things.Odd{}.Start()
}
