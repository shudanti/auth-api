package service

import (
	"context"
	pb "gitlab.com/wenill/protobuf-go/pb/health"
)

type IHealthUsecase interface {
	HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckReply, error)
}
