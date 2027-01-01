package worker

import (
	"context"

	"go.uber.org/zap"
)

type DLQWorker struct{ logger *zap.Logger }

func NewDLQWorker(logger *zap.Logger) *DLQWorker { return &DLQWorker{logger: logger} }

func (d *DLQWorker) Handle(ctx context.Context, body []byte) error {
	d.logger.Warn("dead letter received", zap.ByteString("payload", body))
	return nil
}