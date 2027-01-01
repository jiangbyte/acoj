package mq

import (
	"fmt"
	"service-similarity/internal/config"
	"sync"

	"github.com/streadway/amqp"
	"github.com/zeromicro/go-zero/core/logx"
)

type consumeAck struct {
	tag      uint64
	nack     bool
	multiple bool
	requeue  bool
	resp     chan error
}

type RabbitMQManager struct {
	Conn           *amqp.Connection
	CommonChannel  *amqp.Channel
	PublishChannel *amqp.Channel
	config         config.RabbitMQConfig
	consumeMu      sync.Mutex
	publishMu      sync.Mutex
	ackCh          chan consumeAck
	ackDone        chan struct{}
	closeOnce      sync.Once
}

func NewRabbitMQManager(c config.RabbitMQConfig) (*RabbitMQManager, error) {
	conn, err := amqp.DialConfig(c.Host, amqp.Config{
		Vhost: c.VirtualHost,
	})
	if err != nil {
		return nil, err
	}

	commonCh, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}
	publishCh, err := conn.Channel()
	if err != nil {
		_ = commonCh.Close()
		conn.Close()
		return nil, err
	}

	manager := &RabbitMQManager{
		Conn:           conn,
		CommonChannel:  commonCh,
		PublishChannel: publishCh,
		config:         c,
		ackCh:          make(chan consumeAck, 32),
		ackDone:        make(chan struct{}),
	}
	go manager.runAckLoop()

	logx.Info("RabbitMQ 连接成功")
	return manager, nil
}

func (r *RabbitMQManager) IsReady() bool {
	return r.Conn != nil && !r.Conn.IsClosed()
}

func (r *RabbitMQManager) Close() error {
	var closeErr error
	r.closeOnce.Do(func() {
		if r.ackCh != nil {
			close(r.ackCh)
			<-r.ackDone
		}

		r.consumeMu.Lock()
		if r.CommonChannel != nil {
			_ = r.CommonChannel.Close()
			r.CommonChannel = nil
		}
		r.consumeMu.Unlock()

		r.publishMu.Lock()
		if r.PublishChannel != nil {
			_ = r.PublishChannel.Close()
			r.PublishChannel = nil
		}
		r.publishMu.Unlock()

		if r.Conn != nil {
			closeErr = r.Conn.Close()
			r.Conn = nil
		}
	})
	return closeErr
}

func (r *RabbitMQManager) GetChannel() (*amqp.Channel, error) {
	if !r.IsReady() {
		return nil, fmt.Errorf("RabbitMQ 连接不可用")
	}
	return r.Conn.Channel()
}

func (r *RabbitMQManager) DeclareQueue(name string) error {
	r.consumeMu.Lock()
	defer r.consumeMu.Unlock()
	if r.CommonChannel == nil {
		return fmt.Errorf("RabbitMQ channel 不可用")
	}
	_, err := r.CommonChannel.QueueDeclare(name, true, false, false, false, nil)
	return err
}

func (r *RabbitMQManager) Qos(prefetch int) error {
	r.consumeMu.Lock()
	defer r.consumeMu.Unlock()
	if r.CommonChannel == nil {
		return fmt.Errorf("RabbitMQ channel 不可用")
	}
	return r.CommonChannel.Qos(prefetch, 0, false)
}

func (r *RabbitMQManager) Consume(queue string) (<-chan amqp.Delivery, error) {
	r.consumeMu.Lock()
	defer r.consumeMu.Unlock()
	if r.CommonChannel == nil {
		return nil, fmt.Errorf("RabbitMQ channel 不可用")
	}
	return r.CommonChannel.Consume(queue, "", false, false, false, false, nil)
}

// Publish 走独立发送 Channel，避免与消费确认交叉使用同一条 Channel。
func (r *RabbitMQManager) Publish(exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	r.publishMu.Lock()
	defer r.publishMu.Unlock()
	if r.PublishChannel == nil {
		return fmt.Errorf("RabbitMQ publish channel 不可用")
	}
	return r.PublishChannel.Publish(exchange, key, mandatory, immediate, msg)
}

func (r *RabbitMQManager) Ack(tag uint64, multiple bool) error {
	return r.submitAck(consumeAck{tag: tag, multiple: multiple, resp: make(chan error, 1)})
}

func (r *RabbitMQManager) Nack(tag uint64, multiple, requeue bool) error {
	return r.submitAck(consumeAck{tag: tag, nack: true, multiple: multiple, requeue: requeue, resp: make(chan error, 1)})
}

func (r *RabbitMQManager) submitAck(req consumeAck) error {
	if r.ackCh == nil {
		return fmt.Errorf("RabbitMQ ack 调度未启动")
	}
	defer func() {
		if recover() != nil {
			req.resp <- fmt.Errorf("RabbitMQ ack 调度已关闭")
		}
	}()
	r.ackCh <- req
	return <-req.resp
}

func (r *RabbitMQManager) runAckLoop() {
	defer close(r.ackDone)
	for req := range r.ackCh {
		req.resp <- r.doAck(req)
	}
}

func (r *RabbitMQManager) doAck(req consumeAck) error {
	r.consumeMu.Lock()
	defer r.consumeMu.Unlock()
	if r.CommonChannel == nil {
		return fmt.Errorf("RabbitMQ channel 不可用")
	}
	if req.nack {
		return r.CommonChannel.Nack(req.tag, req.multiple, req.requeue)
	}
	return r.CommonChannel.Ack(req.tag, req.multiple)
}
