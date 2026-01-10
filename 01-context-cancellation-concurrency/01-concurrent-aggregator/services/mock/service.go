package mock

import (
	"context"
	"time"
)

type (
	Service[T any] struct {
		Response Response[T]
	}

	Response[T any] struct {
		Sleep time.Duration
		Val   T
		Err   error
	}
)

func (s Service[T]) GetResponse(ctx context.Context) (T, error) {
	t := new(T)

	select {
	case <-time.After(s.Response.Sleep):
		return s.Response.Val, s.Response.Err
	case <-ctx.Done():
		return *t, ctx.Err()
	}
}
