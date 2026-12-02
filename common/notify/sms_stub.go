package notify

import "context"

// SMSStub 短信通道占位，供后续厂商对接；本期一律返回未实现。
type SMSStub struct{}

func NewSMSStub() *SMSStub { return &SMSStub{} }

func (s *SMSStub) Channel() string { return "sms" }

func (s *SMSStub) Send(ctx context.Context, msg Message) error {
	return ErrNotImplemented
}
