package order

import (
	"context"

	"concurrent-aggregator/services/mock"
)

type (
	Response struct {
		Order string `json:"order"`
	}

	Service interface {
		GetOrder(ctx context.Context, id int) (Response, error)
	}

	mockService struct {
		mockService mock.Service[Response]
	}
)

func NewMockService(response mock.Response[Response]) Service {
	return mockService{mockService: mock.Service[Response]{Response: response}}
}

func (s mockService) GetOrder(ctx context.Context, _ int) (Response, error) {
	return s.mockService.GetResponse(ctx)
}
