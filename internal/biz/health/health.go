package health

import (
	"context"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/hmbroker"
	pb "gitlab.com/wenill/protobuf-go/pb/health"
)

type HealthUsecase struct {
	log *log.Helper
	cf  *conf.Config
}

func NewHealthUsecase(
	logger log.Logger,
	cf *conf.Config,
) *HealthUsecase {
	return &HealthUsecase{
		log: log.NewHelper(log.With(logger, "biz", "health")),
		cf:  cf,
	}
}

func (uc *HealthUsecase) HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckReply, error) {

	return &pb.HealthCheckReply{
		Message: strconv.FormatInt(time.Now().UnixMicro(), 10),
	}, nil
}

func (uc *HealthUsecase) MessageCheckPong(ctx context.Context, msg *hmbroker.TypedMessage[*pb.HealthCheckMessage]) error {
	payload := msg.Payload
	uc.log.WithContext(ctx).Info(payload.Data.Message)
	return nil
}
