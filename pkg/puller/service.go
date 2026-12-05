package puller

import (
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/mkrss/plus-core/pkg/v2/puller/adapter"
	"github.com/mkrss/plus-core/pkg/v2/puller/config"
	"github.com/mkrss/plus-core/pkg/v2/puller/cursor"
	"github.com/mkrss/plus-core/pkg/v2/puller/dispatcher"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
	"github.com/mkrss/plus-core/pkg/v2/puller/scheduler"
	"github.com/mkrss/plus-core/pkg/v2/puller/worker"
)

type PullerService struct {
	Scheduler *scheduler.Scheduler
}

func NewPullerService(cfg config.PullerConfig, db gdb.DB, mqProducer mq.Producer) *PullerService {
	disp := dispatcher.NewDispatcher()

	// 厂商动态注册
	for _, vendor := range cfg.Vendors {
		switch vendor {
		case "TEST":
			disp.Register("TEST", adapter.NewTestAdapter())
		}
	}
	if len(cfg.Vendors) == 0 {
		return nil
	}
	return &PullerService{
		Scheduler: &scheduler.Scheduler{
			Dispatcher: disp,
			CursorRepo: cursor.NewMysqlCursorRepo(db),
			Worker:     worker.NewPullWorker(disp, mqProducer),
		},
	}
}
