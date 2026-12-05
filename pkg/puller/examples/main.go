// Package examples contains an embeddable Puller startup example. The caller
// owns configuration loading and supplies secrets through its normal config
// provider; this package contains no connection credentials.
package examples

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/mkrss/plus-core/pkg/v2/puller"
	"github.com/mkrss/plus-core/pkg/v2/puller/config"
	"github.com/mkrss/plus-core/pkg/v2/puller/mq"
)

// StartPuller creates MySQL and RabbitMQ clients from caller-provided
// configuration, starts one scheduler loop per configured vendor, and closes
// the clients after ctx is cancelled. The application must keep ctx alive for
// as long as it wants the Puller to run.
func StartPuller(ctx context.Context, conf config.FullConfig) error {
	if ctx == nil {
		return errors.New("puller example: context is required")
	}
	if len(conf.Puller.Vendors) == 0 {
		return errors.New("puller example: at least one vendor is required")
	}
	if conf.MySQL.DSN == "" {
		return errors.New("puller example: MySQL DSN is required")
	}
	if conf.MQ.DSN == "" {
		return errors.New("puller example: RabbitMQ DSN is required")
	}

	db, err := gdb.New(gdb.ConfigNode{Type: "mysql", Link: conf.MySQL.DSN})
	if err != nil {
		return fmt.Errorf("create MySQL client: %w", err)
	}
	producer, err := mq.NewMQProducer(ctx, conf.MQ.DSN)
	if err != nil {
		_ = db.Close(context.Background())
		return fmt.Errorf("create RabbitMQ producer: %w", err)
	}
	service := puller.NewPullerService(conf.Puller, db, producer)
	if service == nil {
		_ = producer.Close(context.Background())
		_ = db.Close(context.Background())
		return errors.New("puller example: no puller service was configured")
	}

	var workers sync.WaitGroup
	for _, vendor := range conf.Puller.Vendors {
		workers.Add(1)
		go func(vendor string) {
			defer workers.Done()
			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()
			for {
				if err := service.Scheduler.RunVendorPull(ctx, vendor); err != nil {
					log.Printf("puller vendor=%s failed: %v", vendor, err)
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}(vendor)
	}

	go func() {
		<-ctx.Done()
		workers.Wait()
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := producer.Close(closeCtx); err != nil {
			log.Printf("close RabbitMQ producer: %v", err)
		}
		if err := db.Close(closeCtx); err != nil {
			log.Printf("close MySQL client: %v", err)
		}
	}()
	return nil
}
