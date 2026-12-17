package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	messageLib "github.com/mkrss/plus-core/core/v2/message"
	queueLib "github.com/mkrss/plus-core/core/v2/queue"
	"github.com/mkrss/plus-core/sdk/v2/message"
	"github.com/mkrss/plus-core/sdk/v2/queue"
	"github.com/mkrss/rabbitmq-go"
)

func NewRabbitMQ(
	ctx context.Context,
	dsn string,
	maxConnections int,
	reconnectInterval int,
	cfg *rabbitmq.Config,
	logger rabbitmq.Logger,
) (*RabbitMQ, error) {
	p, err := NewConnectionPool(ctx, dsn, maxConnections, reconnectInterval, logger, cfg)
	if err != nil {
		return nil, err
	}
	r := &RabbitMQ{
		producers:  map[string]*rabbitmq.Publisher{},
		consumers:  make([]*rabbitmq.Consumer, 0),
		rpcClients: map[string]*rabbitmq.RpcClient{},
		closedCh:   make(chan struct{}),
		Logger:     logger,
		pool:       p,
	}

	return r, nil
}

// RabbitMQ cache implement
type RabbitMQ struct {
	Handler          []rabbitmq.Handler
	mux              sync.RWMutex
	consumers        []*rabbitmq.Consumer
	ConsumerOptions  *rabbitmq.ConsumerOptions
	producers        map[string]*rabbitmq.Publisher
	rpcClients       map[string]*rabbitmq.RpcClient
	PublisherOptions *rabbitmq.PublisherOptions
	Logger           rabbitmq.Logger
	pool             *ConnectionPool
	closed           bool
	closedCh         chan struct{}
	active           sync.WaitGroup
}

func (r *RabbitMQ) beginOperation() error {
	r.mux.Lock()
	defer r.mux.Unlock()
	if r.closed {
		return errors.New("rabbitmq client is shut down")
	}
	r.active.Add(1)
	return nil
}

func (r *RabbitMQ) String() string {
	return "rabbitmq"
}

func (r *RabbitMQ) newConsumer(ctx context.Context, queueName string, handler rabbitmq.Handler, options queueLib.ConsumeOptions) (*rabbitmq.Consumer, error) {
	var err error
	var conn *rabbitmq.Conn
	conn, err = r.pool.GetConnection(ctx)
	if err != nil {
		return nil, err
	}
	var optionFuncs []func(*rabbitmq.ConsumerOptions)
	if options.BindingExchange.Declare {
		optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeDeclare)
	}
	if options.BindingExchange.Durable {
		optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeDurable)
	}
	if options.BindingExchange.Passive {
		optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangePassive)
	}
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsQueueDurable)
	// 持久消费者队列必须使用 Quorum。若遗留 Classic 队列未迁移，此声明会快速失败，
	// 避免静默违反高可用约定。
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsQueueQuorum)
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeName(options.BindingExchange.Name))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsExchangeKind(options.BindingExchange.Kind))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsLogger(r.Logger))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsRoutingKeys(options.BindingRoutingKeys))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsConsumerName(options.ConsumerName))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsConcurrency(options.Concurrency))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsConsumerAutoAck(options.ConsumerAutoAck))
	optionFuncs = append(optionFuncs, rabbitmq.WithConsumerOptionsQOSPrefetch(options.QOSPrefetch))
	return rabbitmq.NewConsumer(ctx,
		conn,
		handler,
		queueName,
		optionFuncs...,
	)
}

func (r *RabbitMQ) newProducer(exchange string) (*rabbitmq.Publisher, error) {
	conn, err := r.pool.GetConnection(r.pool.Context())
	if err != nil {
		return nil, err
	}
	options := rabbitmq.PublisherOptions{}
	if r.PublisherOptions != nil {
		options = *r.PublisherOptions
	}
	optionFuncs := []func(*rabbitmq.PublisherOptions){
		rabbitmq.WithPublisherOptionsLogger(r.Logger),
		rabbitmq.WithPublisherOptionsExchangeName(exchange),
		rabbitmq.WithPublisherOptionsConfirm,
	}
	if options.Logger != nil {
		optionFuncs[0] = rabbitmq.WithPublisherOptionsLogger(options.Logger)
	}
	if options.ExchangeOptions.Kind != "" {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangeKind(options.ExchangeOptions.Kind))
	}
	if options.ExchangeOptions.Durable {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangeDurable)
	}
	if options.ExchangeOptions.AutoDelete {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangeAutoDelete)
	}
	if options.ExchangeOptions.Internal {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangeInternal)
	}
	if options.ExchangeOptions.Passive {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangePassive)
	}
	if options.ExchangeOptions.Declare {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangeDeclare)
	}
	if options.ExchangeOptions.Args != nil {
		optionFuncs = append(optionFuncs, rabbitmq.WithPublisherOptionsExchangeArgs(options.ExchangeOptions.Args))
	}
	publisher, err := rabbitmq.NewPublisher(r.pool.Context(), conn, optionFuncs...)
	if err != nil {
		return nil, err
	}
	publisher.NotifyReturn(func(returned rabbitmq.Return) {
		glog.Warning(r.pool.Context(), "RabbitMQ returned an unroutable message",
			"exchange", returned.Exchange,
			"routingKey", returned.RoutingKey,
			"replyCode", returned.ReplyCode,
			"replyText", returned.ReplyText,
			"messageId", returned.MessageId,
		)
	})
	return publisher, nil
}

// Publish 消息入生产者
func (r *RabbitMQ) Publish(ctx context.Context, message messageLib.IMessage, optionFuncs ...func(*queueLib.PublishOptions)) error {
	if err := r.beginOperation(); err != nil {
		return err
	}
	defer r.active.Done()
	if message == nil {
		return errors.New("rabbitmq message cannot be nil")
	}
	// exchange exchangeType routingKey
	rb, err := queue.Marshal(message.GetValue())
	if err != nil {
		return err
	}
	options := &queueLib.PublishOptions{
		ContentType: "application/json",
		MessageID:   gctx.CtxId(ctx),
	}
	for _, optionFunc := range optionFuncs {
		optionFunc(options)
	}
	r.mux.Lock()
	if r.closed {
		r.mux.Unlock()
		return errors.New("rabbitmq client is shut down")
	}
	p := r.producers[options.Exchange]
	if p == nil {
		p, err = r.newProducer(options.Exchange)
		if err != nil {
			r.mux.Unlock()
			glog.Warning(ctx, "rabbitmq newProducer error:", err)
			return err
		}
		r.producers[options.Exchange] = p
	}
	r.mux.Unlock()

	confirms, err := p.PublishWithDeferredConfirmWithContext(
		ctx,
		rb,
		[]string{message.GetRoutingKey()},
		rabbitmq.WithPublishOptionsExchange(options.Exchange),
		rabbitmq.WithPublishOptionsContentType(options.ContentType),
		rabbitmq.WithPublishOptionsMessageID(options.MessageID),
		rabbitmq.WithPublishOptionsAppID(options.AppID),
		rabbitmq.WithPublishOptionsUserID(options.UserID),
		rabbitmq.WithPublishOptionsReplyTo(options.ReplyTo),
		rabbitmq.WithPublishOptionsMandatory,
		rabbitmq.WithPublishOptionsPersistentDelivery,
	)
	if err != nil {
		return err
	}
	for _, confirmation := range confirms {
		acked, err := confirmation.WaitContext(ctx)
		if err != nil {
			return err
		}
		if !acked {
			return errors.New("rabbitmq broker negatively acknowledged message")
		}
	}
	return nil
}

func (r *RabbitMQ) newRpcClient(optionFuncs ...func(*rabbitmq.ClientOptions)) (*rabbitmq.RpcClient, error) {
	conn, err := r.pool.GetConnection(r.pool.Context())
	if err != nil {
		return nil, err
	}
	// RPC 请求队列在此适配器中是持久命名队列。保留 x-expires 等调用方参数，
	// 同时强制使用 Quorum。
	optionFuncs = append(optionFuncs, func(options *rabbitmq.ClientOptions) {
		if options.QueueOptions.Args == nil {
			options.QueueOptions.Args = rabbitmq.Table{}
		}
		options.QueueOptions.Args["x-queue-type"] = "quorum"
		options.QueueOptions.Durable = true
		options.QueueOptions.AutoDelete = false
		options.QueueOptions.Exclusive = false
	})
	optionFuncs = append([]func(*rabbitmq.ClientOptions){rabbitmq.WithClientOptionsLogger(r.Logger)}, optionFuncs...)
	return rabbitmq.NewRpcClient(r.pool.Context(), conn, optionFuncs...)
}

// RpcRequest AMQP RPC Request
func (r *RabbitMQ) RpcRequest(ctx context.Context, key string, data []byte, optionFuncs ...func(*queueLib.ClientOptions)) ([]byte, error) {
	if err := r.beginOperation(); err != nil {
		return nil, err
	}
	defer r.active.Done()
	options := queueLib.GetDefaultClientOptions(key)
	for _, optionFunc := range optionFuncs {
		optionFunc(&options)
	}
	var (
		p    *rabbitmq.RpcClient
		err  error
		resp []byte
	)
	optFuncs := []func(*rabbitmq.ClientOptions){func(clientOptions *rabbitmq.ClientOptions) {
		clientOptions.ConsumeOptions.Name = options.ConsumeOptions.ConsumerName
		clientOptions.ConsumeOptions.AutoAck = options.ConsumeOptions.ConsumerAutoAck
		clientOptions.ConsumeOptions.Exclusive = options.ConsumeOptions.Exclusive
		clientOptions.QueueOptions.Durable = options.QueueOptions.Durable
		clientOptions.QueueOptions.AutoDelete = options.QueueOptions.AutoDelete
		clientOptions.QueueOptions.Exclusive = options.QueueOptions.Exclusive
		clientOptions.QueueOptions.NoWait = options.QueueOptions.NoWait
		clientOptions.QueueOptions.Passive = options.QueueOptions.Passive
		clientOptions.QueueOptions.Declare = options.QueueOptions.Declare
		clientOptions.QueueOptions.Args = options.QueueOptions.Args
		clientOptions.ExchangeOptions = rabbitmq.ExchangeOptions{
			Name:       options.ExchangeOptions.Name,
			Kind:       options.ExchangeOptions.Kind,
			Durable:    options.ExchangeOptions.Durable,
			AutoDelete: options.ExchangeOptions.AutoDelete,
			Internal:   options.ExchangeOptions.Internal,
			NoWait:     options.ExchangeOptions.NoWait,
			Passive:    options.ExchangeOptions.Passive,
			Args:       options.ExchangeOptions.Args,
			Declare:    options.ExchangeOptions.Declare,
		}
		clientOptions.PublishOptions.Exchange = options.PublishOptions.Exchange
		clientOptions.PublishOptions.ContentType = options.PublishOptions.ContentType
		clientOptions.PublishOptions.ReplyTo = options.PublishOptions.ReplyTo
		clientOptions.PublishOptions.MessageID = options.PublishOptions.MessageID
		clientOptions.PublishOptions.UserID = options.PublishOptions.UserID
		clientOptions.PublishOptions.AppID = options.PublishOptions.AppID
		clientOptions.PublishOptions.Mandatory = options.PublishOptions.Mandatory
		clientOptions.PublishOptions.Immediate = options.PublishOptions.Immediate
		clientOptions.ConfirmMode = options.ConfirmMode
	}}
	r.mux.Lock()
	if r.closed {
		r.mux.Unlock()
		return nil, errors.New("rabbitmq client is shut down")
	}
	p = r.rpcClients[options.GroupName]
	if p == nil {
		p, err = r.newRpcClient(optFuncs...)
		if err != nil {
			r.mux.Unlock()
			glog.Warning(ctx, "rabbitmq new rpcClient error:", err)
			return nil, err
		}
		r.rpcClients[options.GroupName] = p
	}
	r.mux.Unlock()

	resp, err = p.PublishWithContext(
		ctx,
		data,
		key,
	)
	return resp, err
}

// Consumer 监听消费者
func (r *RabbitMQ) Consumer(ctx context.Context, queueName string, consumerFunc queueLib.ConsumerFunc, optionFuncs ...func(*queueLib.ConsumeOptions)) {
	options := queueLib.GetDefaultConsumeOptions()
	for _, optionFunc := range optionFuncs {
		optionFunc(&options)
	}
	var c *rabbitmq.Consumer
	var err error
	//var ok bool
	if err := r.beginOperation(); err != nil {
		glog.Warning(ctx, "rabbitmq consumer registration rejected:", err)
		return
	}
	defer r.active.Done()
	//if c, ok = r.consumers[queueName]; !ok {
	handler := func(ctx context.Context, rw *rabbitmq.ResponseWriter, d rabbitmq.Delivery) rabbitmq.Action {
		//glog.Debug(ctx, fmt.Sprintf("rabbitmq handle raw message: %s", gconv.String(d)))
		m := messageFromDelivery(d)
		handleErr := consumerFunc(ctx, rw, m)
		if handleErr != nil {
			glog.Warning(ctx, fmt.Sprintf("RabbitMQ requeue error:%s msg: %v", handleErr.Error(), gconv.String(m)))
			return rabbitmq.NackRequeue
		}
		// rabbitmq.Ack, rabbitmq.NackDiscard, rabbitmq.NackRequeue
		return rabbitmq.Ack
	}
	c, err = r.newConsumer(ctx, queueName, handler, options)
	if err != nil {
		glog.Error(ctx, "rabbitmq newConsumer error:", err)
		return
	}
	r.mux.Lock()
	if r.closed {
		r.mux.Unlock()
		c.Close(ctx)
		return
	}
	r.consumers = append(r.consumers, c)
	r.mux.Unlock()
	//r.consumers[queueName] = c
	//}

}

func messageFromDelivery(d rabbitmq.Delivery) *message.Message {
	m := &message.Message{}
	m.SetValue(d.Body)
	m.SetRoutingKey(d.RoutingKey)
	m.SetExchange(d.Exchange)
	m.SetId(d.MessageId)
	if d.Redelivered {
		// AMQP exposes only a redelivered flag. DeliveryTag is a channel-scoped
		// sequence number, not a retry count.
		m.SetErrorCount(1)
	}
	return m
}

func (r *RabbitMQ) Run(ctx context.Context) {
	if ctx == nil {
		return
	}
	select {
	case <-ctx.Done():
	case <-r.closedCh:
	}
}

func (r *RabbitMQ) Shutdown(ctx context.Context) {
	r.mux.Lock()
	if r.closed {
		r.mux.Unlock()
		return
	}
	r.closed = true
	close(r.closedCh)
	r.mux.Unlock()
	r.active.Wait()

	r.mux.Lock()
	producers := make([]*rabbitmq.Publisher, 0, len(r.producers))
	for _, pd := range r.producers {
		producers = append(producers, pd)
	}
	consumers := append([]*rabbitmq.Consumer(nil), r.consumers...)
	rpcClients := make([]*rabbitmq.RpcClient, 0, len(r.rpcClients))
	for _, client := range r.rpcClients {
		rpcClients = append(rpcClients, client)
	}
	r.mux.Unlock()

	for _, pd := range producers {
		pd.Close(ctx)
	}
	for _, pushConsumer := range consumers {
		pushConsumer.Close(ctx)
	}
	for _, client := range rpcClients {
		client.Close(ctx)
	}
	if r.pool != nil {
		err := r.pool.Close(ctx)
		if err != nil {
			glog.Warning(ctx, "rabbitmq conn close error:", err.Error())
		}
	}
}
