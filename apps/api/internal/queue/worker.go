package queue

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func StartWorkers(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)

	group.Go(func() error {
		return StartUnban(ctx)
	})
	group.Go(func() error {
		return StartNotify(ctx)
	})

	return group.Wait()
}
