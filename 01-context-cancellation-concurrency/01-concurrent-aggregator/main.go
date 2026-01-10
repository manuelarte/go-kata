package main

import (
	"errors"
	"fmt"
	"time"

	"concurrent-aggregator/aggregator"
	"concurrent-aggregator/services"
)

//nolint:gochecknoglobals,unused // utilities to test the functionality
var (
	profileSuccessResponse = func(sleep time.Duration) services.MockResponse {
		return services.MockResponse{
			Sleep: sleep,
			Val:   "Alice",
		}
	}
	orderSuccessResponse = func(sleep time.Duration) services.MockResponse {
		return services.MockResponse{
			Sleep: sleep,
			Val:   "5",
		}
	}
	errorResponse = func(sleep time.Duration) services.MockResponse {
		return services.MockResponse{
			Sleep: sleep,
			Err:   errors.New("network error"),
		}
	}
)

func main() {
	ps := services.NewProfileMockService(profileSuccessResponse(time.Millisecond))
	os := services.NewOrderMockService(orderSuccessResponse(time.Millisecond))
	ua := aggregator.New(ps, os, aggregator.WithTimeout(time.Microsecond*2))

	start := time.Now()

	result, err := ua.Aggregate(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	fmt.Printf("Took: %v\n", time.Since(start))
}
