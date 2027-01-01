package logic

import (
	"context"
	"encoding/json"
	"errors"
	"service-similarity/internal/core"
	"service-similarity/internal/mq"
	"service-similarity/internal/svc"
	"sync"
	"time"

	"github.com/streadway/amqp"
	"github.com/zeromicro/go-zero/core/logx"
)

type CommonLogic struct {
	ctx       context.Context
	svcCtx    *svc.ServiceContext
	semaphore chan struct{} // 控制并发数量的信号量
}

/**
 * 创建相似度消费者；并发上限来自 Nacos Consumer 配置。
 */
func NewCommonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommonLogic {
	// 1. 校验 MaxConcurrency，非法回落 2
	maxConcurrency := svcCtx.Config.Consumer.MaxConcurrency
	if maxConcurrency <= 0 {
		maxConcurrency = 2
	}
	return &CommonLogic{
		ctx:       ctx,
		svcCtx:    svcCtx,
		semaphore: make(chan struct{}, maxConcurrency),
	}
}

/**
 * 启动相似度队列消费，Prefetch 与信号量同量级。
 */
func (l *CommonLogic) StartConsumer() {
	if err := l.svcCtx.Initializer.WaitReady(l.ctx); err != nil {
		logx.Errorf("等待数据库初始化失败，相似消费者未启动: %v", err)
		return
	}

	manager := l.svcCtx.Initializer.GetRabbitMQManager()
	if manager == nil {
		logx.Error("RabbitMQ 未初始化，相似消费者未启动")
		return
	}

	if err := manager.DeclareQueue(l.svcCtx.Config.RabbitMQ.Common.SimilarityQueue); err != nil {
		logx.Errorf("无法声明问题队列: %v", err)
		return
	}

	// 1. Prefetch 对齐并发上限
	prefetch := l.svcCtx.Config.Consumer.Prefetch
	if prefetch <= 0 {
		prefetch = len(l.semaphore)
		if prefetch <= 0 {
			prefetch = 2
		}
	}
	if err := manager.Qos(prefetch); err != nil {
		logx.Errorf("设置Qos失败: %v", err)
		return
	}

	// 2. 注册消费者
	msgs, err := manager.Consume(l.svcCtx.Config.RabbitMQ.Common.SimilarityQueue)
	if err != nil {
		logx.Errorf("注册相似消费者失败: %v", err)
		return
	}

	logx.Infof("相似消费者已成功启动 (concurrency=%d prefetch=%d)", len(l.semaphore), prefetch)

	var wg sync.WaitGroup

	for d := range msgs {
		wg.Add(1)
		l.semaphore <- struct{}{} // 获取信号量

		go func(delivery amqp.Delivery) {
			defer wg.Done()
			defer func() { <-l.semaphore }() // 释放信号量

			l.processMessage(delivery)
		}(d)
	}

	wg.Wait()
}

// 为每个消息创建独立的上下文，避免上下文取消影响其他处理
func (l *CommonLogic) processMessage(delivery amqp.Delivery) {
	var similarityMessage mq.SimilarityMessage
	if err := json.Unmarshal(delivery.Body, &similarityMessage); err != nil {
		logx.Errorf("解码 JSON 出错: %v", err)
		if err := l.nack(delivery, false, false); err != nil {
			logx.Errorf("拒绝消息失败: %v", err)
		}
		return
	}

	timeout := similarityTimeout(len(similarityMessage.LibIDs))
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	workspace, result := core.NewWorkspace(ctx, l.svcCtx.Config, similarityMessage, l.svcCtx)
	if result != nil {
		if err := l.sendResultToMQ(result); err != nil {
			logx.Errorf("发送结果到MQ失败: %v", err)
			if err := l.nack(delivery, false, true); err != nil {
				logx.Errorf("拒绝消息失败: %v", err)
			}
			return
		}
		if err := l.ack(delivery); err != nil {
			logx.Errorf("确认消息失败: %v", err)
		}
		return
	}

	resultMessage := workspace.Execute()
	timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
	execOK := resultMessage != nil && resultMessage.IsOK
	switch decideTimeoutAction(timedOut, execOK, similarityRetryCount(delivery.Headers)) {
	case timeoutActionRetry:
		retryCount := similarityRetryCount(delivery.Headers) + 1
		logx.Errorf("查重任务超时，重新投递: taskId=%s timeout=%s retry=%d",
			similarityMessage.TaskID, timeout, retryCount)
		if err := l.republishWithRetry(delivery, retryCount); err != nil {
			logx.Errorf("超时任务重新投递失败: %v", err)
			if err := l.nack(delivery, false, true); err != nil {
				logx.Errorf("拒绝消息失败: %v", err)
			}
			workspace.Cleanup()
			return
		}
		if err := l.ack(delivery); err != nil {
			logx.Errorf("确认消息失败: %v", err)
		}
		workspace.Cleanup()
		return
	case timeoutActionFail:
		logx.Errorf("查重任务超时且超过重试上限，标记失败: taskId=%s timeout=%s",
			similarityMessage.TaskID, timeout)
		failResult := &mq.SimilarityResultMessage{
			ReportID:  similarityMessage.ReportID,
			TaskID:    similarityMessage.TaskID,
			Threshold: similarityMessage.Threshold,
			TaskType:  similarityMessage.TaskType,
			IsOK:      false,
		}
		if err := l.sendResultToMQ(failResult); err != nil {
			logx.Errorf("发送超时失败结果到MQ失败: %v", err)
			if err := l.nack(delivery, false, true); err != nil {
				logx.Errorf("拒绝消息失败: %v", err)
			}
			workspace.Cleanup()
			return
		}
		if err := l.ack(delivery); err != nil {
			logx.Errorf("确认消息失败: %v", err)
		}
		workspace.Cleanup()
		return
	}

	if err := l.sendResultToMQ(resultMessage); err != nil {
		logx.Errorf("发送结果到MQ失败: %v", err)
		if err := l.nack(delivery, false, true); err != nil {
			logx.Errorf("拒绝消息失败: %v", err)
		}
		workspace.Cleanup()
		return
	}

	if err := l.ack(delivery); err != nil {
		logx.Errorf("确认消息失败: %v", err)
	}
	workspace.Cleanup()

	logx.Infof("========== OK ==========")
}

func (l *CommonLogic) republishWithRetry(delivery amqp.Delivery, retryCount int) error {
	manager := l.svcCtx.Initializer.GetRabbitMQManager()
	if manager == nil {
		return errors.New("RabbitMQ 未初始化")
	}
	return manager.Publish(
		l.svcCtx.Config.RabbitMQ.Common.SimilarityExchange,
		l.svcCtx.Config.RabbitMQ.Common.SimilarityRoutingKey,
		false,
		false,
		amqp.Publishing{
			Headers:      cloneHeadersWithRetry(delivery.Headers, retryCount),
			ContentType:  delivery.ContentType,
			Body:         delivery.Body,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)
}

func (l *CommonLogic) sendResultToMQ(result *mq.SimilarityResultMessage) error {
	body, err := json.Marshal(result)
	if err != nil {
		return err
	}

	manager := l.svcCtx.Initializer.GetRabbitMQManager()
	if manager == nil {
		return errors.New("RabbitMQ 未初始化")
	}

	return manager.Publish(
		l.svcCtx.Config.RabbitMQ.Common.ResultExchange,
		l.svcCtx.Config.RabbitMQ.Common.ResultRoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
		},
	)
}

func (l *CommonLogic) ack(delivery amqp.Delivery) error {
	manager := l.svcCtx.Initializer.GetRabbitMQManager()
	if manager == nil {
		return errors.New("RabbitMQ 未初始化")
	}
	return manager.Ack(delivery.DeliveryTag, false)
}

func (l *CommonLogic) nack(delivery amqp.Delivery, multiple, requeue bool) error {
	manager := l.svcCtx.Initializer.GetRabbitMQManager()
	if manager == nil {
		return errors.New("RabbitMQ 未初始化")
	}
	return manager.Nack(delivery.DeliveryTag, multiple, requeue)
}
