package service

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/protobuf-go/pb/health"
)

type HealthService struct {
	health.UnimplementedHealthServer

	uc  IHealthUsecase
	log *log.Helper
	cf  *conf.Config
}

func NewHealthService(uc IHealthUsecase, logger log.Logger, cf *conf.Config) *HealthService {
	return &HealthService{uc: uc, log: log.NewHelper(logger), cf: cf}
}

func (s *HealthService) HealthCheck(ctx context.Context, req *health.HealthCheckRequest) (*health.HealthCheckReply, error) {
	ret, err := s.uc.HealthCheck(ctx, req)
	if err != nil {
		return nil, err
	}

	return ret, nil
}
