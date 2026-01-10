package aggregator

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"concurrent-aggregator/services/order"
	"concurrent-aggregator/services/profile"
)

// WithTimeout optional function to set the timeout in an aggregator.
//
//nolint:gochecknoglobals // utility
var WithTimeout = func(timeout time.Duration) func(*UserAggregator) {
	return func(ua *UserAggregator) {
		ua.timeout = timeout
	}
}

type UserAggregator struct {
	profileService profile.Service
	ordersService  order.Service
	timeout        time.Duration
}

func New(ps profile.Service, os order.Service, options ...func(*UserAggregator)) UserAggregator {
	ua := &UserAggregator{
		profileService: ps,
		ordersService:  os,
	}
	for _, option := range options {
		option(ua)
	}

	return *ua
}

func (ua UserAggregator) Aggregate(id int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), ua.timeout)
	defer cancel()

	var (
		user       string
		orderValue string
	)

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		u, err := ua.profileService.GetProfile(ctx, id)
		if err != nil {
			return err
		}

		user = u.Name

		return nil
	})
	g.Go(func() error {
		o, err := ua.ordersService.GetOrder(ctx, id)
		if err != nil {
			return err
		}

		orderValue = o.Order

		return nil
	})

	err := g.Wait()
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("User: %s | Orders: %s", user, orderValue), nil
}
