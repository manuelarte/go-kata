package main

import (
	"errors"
	"fmt"
	"time"

	"concurrent-aggregator/aggregator"
	"concurrent-aggregator/services/mock"
	"concurrent-aggregator/services/order"
	"concurrent-aggregator/services/profile"
)

//nolint:gochecknoglobals,unused // utilities to test the functionality
var (
	profileSuccessResponse = func(sleep time.Duration) mock.Response[profile.Response] {
		return mock.Response[profile.Response]{
			Sleep: sleep,
			Val:   profile.Response{Name: "Alice"},
		}
	}
	orderSuccessResponse = func(sleep time.Duration) mock.Response[order.Response] {
		return mock.Response[order.Response]{
			Sleep: sleep,
			Val:   order.Response{Order: "5"},
		}
	}
	errorOrderResponse = func(sleep time.Duration) mock.Response[order.Response] {
		return mock.Response[order.Response]{
			Sleep: sleep,
			Err:   errors.New("network error"),
		}
	}
)

func main() {
	ps := profile.NewMockService(profileSuccessResponse(time.Millisecond))
	os := order.NewMockService(orderSuccessResponse(time.Millisecond))
	ua := aggregator.New(ps, os, aggregator.WithTimeout(time.Second*2))

	start := time.Now()

	result, err := ua.Aggregate(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	fmt.Printf("Took: %v\n", time.Since(start))
}
