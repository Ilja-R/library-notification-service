package sender

import (
	"context"

	"github.com/Ilja-R/library-notification-service/internal/port/driven"
)

type UseCase struct {
	notifier driven.Notifier
}

func New(smtp driven.Notifier) *UseCase {
	return &UseCase{
		notifier: smtp,
	}
}

func (uc *UseCase) Send(ctx context.Context, recipient string, subject, body string) error {
	if err := uc.notifier.Send(ctx, recipient, subject, body); err != nil {
		return err
	}

	return nil
}
