package produce

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/hmbroker"
	"gitlab.com/wenill/go-helper/hsystem"
	"gitlab.com/wenill/go-helper/htrace"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/event"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
	"go.opentelemetry.io/otel/trace"
	"strings"
)

type AccountProduce struct {
	log            hlog.ILogHelper
	producerClient hmbroker.IProducer
	sysInfo        hsystem.ISystemInfo
}

func NewAccountProduce(
	messageClient hmbroker.IMessageClient,
	logger log.Logger,
	traceProvider trace.TracerProvider,
	sysInfo hsystem.ISystemInfo,
) *AccountProduce {
	sc := &hmbroker.StreamConfig{
		Name:      "WENILL-AUTH-API",
		Retention: hmbroker.InterestPolicy,
		Subjects:  []string{"wenill-auth-api.>"},
	}

	producerClient := hmbroker.NewProducer(messageClient, sc, htrace.Producer(traceProvider))
	return &AccountProduce{
		producerClient: producerClient,
		log:            log.NewHelper(logger),
		sysInfo:        sysInfo,
	}
}

func (p *AccountProduce) PublishAccountCreated(ctx context.Context, in *model.Account) error {
	data := &pb.AccountPublishMessage{
		Header: hmbroker.NewSimpleEventHeader(p.sysInfo.GetUserID()),
		Data: &pb.AccountPublishMessage_Data{
			Id:     in.ID,
			Status: enumsc.AccountStatus(in.Status),
		},
	}
	key := strings.ToLower(fmt.Sprintf("wenill-auth-api.account-create.%s.%s",
		enumsc.UserKind(in.Kind).String(),
		enumsc.Plan(in.Plan).String(),
	))

	go func() {
		err := p.producerClient.Publish(ctx, data.Header.Id, key, data)
		if err != nil {
			p.log.Errorf("publish account created error: %v", err)
		}
	}()
	return nil
}
