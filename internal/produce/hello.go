package produce

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/hmbroker"
	"gitlab.com/wenill/go-helper/hsystem"
	"gitlab.com/wenill/go-helper/htrace"
	pb "gitlab.com/wenill/protobuf-go/pb/health"
	"go.opentelemetry.io/otel/trace"
)

type SampleProduce struct {
	log            hlog.ILogHelper
	producerClient hmbroker.IProducer
	sysInfo        hsystem.ISystemInfo
}

func NewSampleProduce(
	messageClient hmbroker.IMessageClient,
	logger log.Logger,
	traceProvider trace.TracerProvider,
	sysInfo hsystem.ISystemInfo,
) *SampleProduce {
	sc := &hmbroker.StreamConfig{
		Name:      "WENILL-LAYOUT-API",
		Retention: hmbroker.InterestPolicy,
		Subjects:  []string{"wenill-auth-api.>"},
	}

	producerClient := hmbroker.NewProducer(messageClient, sc, htrace.Producer(traceProvider))
	return &SampleProduce{
		producerClient: producerClient,
		log:            log.NewHelper(logger),
		sysInfo:        sysInfo,
	}
}

func (p *SampleProduce) PublishTest(ctx context.Context, in *pb.HealthCheckMessage_Data) error {
	data := &pb.HealthCheckMessage{
		Header: hmbroker.NewSimpleEventHeader(p.sysInfo.GetUserID()),
		Data:   in,
	}

	return p.producerClient.Publish(ctx, data.Header.Id, "wenill-auth-api.test", data)
}
