package services

import (
	"context"
	"time"
)

type (
	ProfileService interface {
		GetProfile(ctx context.Context, id int) (string, error)
	}
	OrderService interface {
		GetOrder(ctx context.Context, id int) (string, error)
	}

	mockService struct {
		response MockResponse
	}

	MockResponse struct {
		Sleep time.Duration
		Val   string
		Err   error
	}
)

func NewProfileMockService(response MockResponse) ProfileService {
	return mockService{response: response}
}

func NewOrderMockService(response MockResponse) OrderService {
	return mockService{response: response}
}

func (s mockService) GetProfile(ctx context.Context, _ int) (string, error) {
	select {
	case <-time.After(s.response.Sleep):
		return s.response.Val, s.response.Err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s mockService) GetOrder(ctx context.Context, _ int) (string, error) {
	select {
	case <-time.After(s.response.Sleep):
		return s.response.Val, s.response.Err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
