package notify

import (
	"context"
	"errors"
)

// ErrNotImplemented 通道尚未对接。
var ErrNotImplemented = errors.New("notify channel not implemented")

// Message 通用通知消息。
type Message struct {
	To      string
	Subject string
	Body    string
}

// Sender 通知发送接口；email / sms 等实现此接口。
type Sender interface {
	// Channel 通道名：email / sms。
	Channel() string
	// Send 发送通知。
	Send(ctx context.Context, msg Message) error
}

// Multi 按通道名分发；未注册通道返回 ErrNotImplemented。
type Multi struct {
	byName map[string]Sender
}

// NewMulti 组装多通道发送器。
func NewMulti(senders ...Sender) *Multi {
	m := &Multi{byName: make(map[string]Sender, len(senders))}
	for _, s := range senders {
		if s == nil {
			continue
		}
		m.byName[s.Channel()] = s
	}
	return m
}

// Send 按 channel 发送；空 channel 默认 email。
func (m *Multi) Send(ctx context.Context, channel string, msg Message) error {
	if channel == "" {
		channel = "email"
	}
	s, ok := m.byName[channel]
	if !ok || s == nil {
		return ErrNotImplemented
	}
	return s.Send(ctx, msg)
}

// Has 是否已注册可用通道。
func (m *Multi) Has(channel string) bool {
	if channel == "" {
		channel = "email"
	}
	_, ok := m.byName[channel]
	return ok
}
