package queue

import "context"

func StartWorkers(ctx context.Context) error {
	return StartUnban(ctx)
}
