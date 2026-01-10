package profile

import (
	"context"

	"concurrent-aggregator/services/mock"
)

type (
	Response struct {
		Name string `json:"name"`
	}

	Service interface {
		GetProfile(ctx context.Context, id int) (Response, error)
	}

	mockService struct {
		mockService mock.Service[Response]
	}
)

func NewMockService(response mock.Response[Response]) Service {
	return mockService{mockService: mock.Service[Response]{Response: response}}
}

func (s mockService) GetProfile(ctx context.Context, _ int) (Response, error) {
	return s.mockService.GetResponse(ctx)
}
