package health

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/hmbroker"
	pb "gitlab.com/wenill/protobuf-go/pb/health"
	"google.golang.org/protobuf/proto"
	"strconv"
	"time"
)

type IHealthProducer interface {
	PublishTest(ctx context.Context, in *pb.HealthCheckMessage_Data) error
}

type HealthUsecase struct {
	log      hlog.ILogHelper
	producer IHealthProducer
	cf       *conf.Config
}

func NewHealthUsecase(
	logger log.Logger,
	cf *conf.Config,
	producer IHealthProducer,
) *HealthUsecase {
	return &HealthUsecase{
		log:      log.NewHelper(log.With(logger, "biz", "health")),
		cf:       cf,
		producer: producer,
	}
}

func (uc *HealthUsecase) HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckReply, error) {
	err := uc.messageCheckPing(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.HealthCheckReply{
		Message: strconv.FormatInt(time.Now().UnixMicro(), 10),
	}, nil
}

func (uc *HealthUsecase) messageCheckPing(ctx context.Context) error {
	uc.log.WithContext(ctx).Info("ping")
	return uc.producer.PublishTest(ctx, &pb.HealthCheckMessage_Data{
		Message: "pong",
	})
}

func (uc *HealthUsecase) MessageCheckPong(ctx context.Context, msg hmbroker.IConsumerMsg) error {
	bytes := msg.Data()
	payload := &pb.HealthCheckMessage{}
	err := proto.Unmarshal(bytes, payload)
	if err != nil {
		return err
	}
	uc.log.WithContext(ctx).Info(payload.Data.Message)
	return nil
}
