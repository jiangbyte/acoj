package mq

import (
	"fmt"
	"service-similarity/internal/config"
	"sync"

	"github.com/streadway/amqp"
	"github.com/zeromicro/go-zero/core/logx"
)

type RabbitMQManager struct {
	Conn          *amqp.Connection
	CommonChannel *amqp.Channel
	config        config.RabbitMQConfig
	channelMu     sync.Mutex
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

	logx.Info("RabbitMQ 连接成功")
	return &RabbitMQManager{
		Conn:          conn,
		CommonChannel: commonCh,
		config:        c,
	}, nil
}

func (r *RabbitMQManager) IsReady() bool {
	return r.Conn != nil && !r.Conn.IsClosed()
}

func (r *RabbitMQManager) Close() error {
	r.channelMu.Lock()
	defer r.channelMu.Unlock()

	if r.CommonChannel != nil {
		_ = r.CommonChannel.Close()
		r.CommonChannel = nil
	}
	if r.Conn != nil {
		err := r.Conn.Close()
		r.Conn = nil
		return err
	}
	return nil
}

func (r *RabbitMQManager) GetChannel() (*amqp.Channel, error) {
	if !r.IsReady() {
		return nil, fmt.Errorf("RabbitMQ 连接不可用")
	}
	return r.Conn.Channel()
}

// Publish 串行化共享 CommonChannel 上的发送，避免并发 Publish 打坏通道。
func (r *RabbitMQManager) Publish(exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	r.channelMu.Lock()
	defer r.channelMu.Unlock()
	if r.CommonChannel == nil {
		return fmt.Errorf("RabbitMQ channel 不可用")
	}
	return r.CommonChannel.Publish(exchange, key, mandatory, immediate, msg)
}

func (r *RabbitMQManager) Ack(tag uint64, multiple bool) error {
	r.channelMu.Lock()
	defer r.channelMu.Unlock()
	if r.CommonChannel == nil {
		return fmt.Errorf("RabbitMQ channel 不可用")
	}
	return r.CommonChannel.Ack(tag, multiple)
}

func (r *RabbitMQManager) Nack(tag uint64, multiple, requeue bool) error {
	r.channelMu.Lock()
	defer r.channelMu.Unlock()
	if r.CommonChannel == nil {
		return fmt.Errorf("RabbitMQ channel 不可用")
	}
	return r.CommonChannel.Nack(tag, multiple, requeue)
}
