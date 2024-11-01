package health

import (
	"context"
	"gitlab.com/wenill/auth-api/internal/helper"
	pb "gitlab.com/wenill/protobuf-go/pb/health"
	"testing"
)

func NewHealthUcMock() *HealthUsecase {
	bc, logger := helper.MockInit()

	uc := NewHealthUsecase(
		NewHealthRepoMock(),
		logger,
		bc.GetConfig(),
	)

	return uc
}

func TestHealthUsecase_HealthCheck(t *testing.T) {
	uc := NewHealthUcMock()
	_, err := uc.HealthCheck(context.TODO(), &pb.HealthCheckRequest{})

	if err != nil {
		t.Fatalf(`HealthCheck not working: %s`, err)
	}
}
