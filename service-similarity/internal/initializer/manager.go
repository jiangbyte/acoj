package initializer

import (
	"context"
	"fmt"
	"service-similarity/internal/config"
	"service-similarity/internal/database"
	repository2 "service-similarity/internal/database/repository"
	"service-similarity/internal/mq"
	"service-similarity/internal/nacos"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type InitializerManager struct {
	config                   config.Config
	mu                       sync.RWMutex
	mysqlManager             *database.MySQLManager
	rabbitMQManager          *mq.RabbitMQManager
	serviceRegistry          *nacos.ServiceRegistryManager
	dataLibraryRepository    repository2.DataLibraryRepository
	taskSimilarityRepository repository2.TaskSimilarityRepository
	ready                    chan struct{}
	readyOnce                sync.Once
	initErr                  error
	closed                   bool
}

func NewInitializerManager(c config.Config) *InitializerManager {
	return &InitializerManager{
		config: c,
		ready:  make(chan struct{}),
	}
}

func (im *InitializerManager) Initialize() error {
	// 初始化 RabbitMQ（同步，因为其他组件依赖它）
	if err := im.initRabbitMQ(); err != nil {
		return err
	}

	// 初始化服务注册（同步）
	im.initServiceRegistry()

	// 异步初始化 MySQL
	go im.initMySQLWithRetry()

	return nil
}

func (im *InitializerManager) initRabbitMQ() error {
	rabbitMQManager, err := mq.NewRabbitMQManager(im.config.RabbitMQ)
	if err != nil {
		logx.Errorf("无法连接到 RabbitMQ: %v", err)
		return err
	}
	im.rabbitMQManager = rabbitMQManager
	return nil
}

func (im *InitializerManager) initServiceRegistry() {
	im.serviceRegistry = nacos.NewServiceRegistryManager(im.config.Nacos, im.config)
	if err := im.serviceRegistry.Register(); err != nil {
		logx.Errorf("服务注册初始化失败: %v", err)
	}
}

func (im *InitializerManager) initMySQLWithRetry() {
	maxRetries := 5
	retryInterval := time.Second * 5
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		mysqlManager, err := database.NewMySQLManager(im.config.MySQL)
		if err != nil {
			lastErr = err
			logx.Errorf("初始化 MySQL 失败 (尝试 %d/%d): %v", i+1, maxRetries, err)

			if i == maxRetries-1 {
				logx.Error("已达到最大重试次数，MySQL 连接失败")
				im.publishInitError(fmt.Errorf("MySQL 初始化失败: %w", lastErr))
				return
			}

			logx.Infof("%v 后重试...", retryInterval)
			time.Sleep(retryInterval)
			continue
		}

		im.mu.Lock()
		if im.closed {
			im.mu.Unlock()
			_ = mysqlManager.Close()
			im.signalReady()
			return
		}
		im.mysqlManager = mysqlManager
		im.dataLibraryRepository = repository2.NewDataLibraryRepository(mysqlManager.DB)
		im.taskSimilarityRepository = repository2.NewTaskSimilarityRepository(mysqlManager.DB)
		im.initErr = nil
		im.mu.Unlock()
		im.signalReady()
		logx.Info("MySQL 连接成功")
		return
	}
}

func (im *InitializerManager) Close() error {
	im.mu.Lock()
	if im.closed {
		im.mu.Unlock()
		return nil
	}
	im.closed = true
	alreadyReady := im.dataLibraryRepository != nil && im.taskSimilarityRepository != nil
	if !alreadyReady && im.initErr == nil {
		im.initErr = fmt.Errorf("initializer closed before database became ready")
	}
	mysqlManager := im.mysqlManager
	rabbitMQManager := im.rabbitMQManager
	serviceRegistry := im.serviceRegistry
	im.mu.Unlock()
	im.signalReady()

	var errs []error

	if serviceRegistry != nil {
		if err := serviceRegistry.Deregister(); err != nil {
			errs = append(errs, err)
		}
	}

	if rabbitMQManager != nil {
		if err := rabbitMQManager.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if mysqlManager != nil {
		if err := mysqlManager.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("关闭资源时发生错误: %v", errs)
	}
	return nil
}

// WaitReady 保持异步初始化，但在消费者开始读取 repository 前建立 happens-before。
func (im *InitializerManager) WaitReady(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-im.ready:
	case <-ctx.Done():
		return ctx.Err()
	}

	im.mu.RLock()
	defer im.mu.RUnlock()
	if im.initErr != nil {
		return im.initErr
	}
	if im.dataLibraryRepository == nil || im.taskSimilarityRepository == nil {
		return fmt.Errorf("MySQL repository 尚未就绪")
	}
	return nil
}

func (im *InitializerManager) publishInitError(err error) {
	im.mu.Lock()
	if im.initErr == nil {
		im.initErr = err
	}
	im.mu.Unlock()
	im.signalReady()
}

func (im *InitializerManager) signalReady() {
	im.readyOnce.Do(func() {
		close(im.ready)
	})
}

// Getters
func (im *InitializerManager) GetMySQLManager() *database.MySQLManager {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.mysqlManager
}

func (im *InitializerManager) GetRabbitMQManager() *mq.RabbitMQManager {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.rabbitMQManager
}

func (im *InitializerManager) GetDataLibraryRepo() repository2.DataLibraryRepository {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.dataLibraryRepository
}

func (im *InitializerManager) GetTaskSimilarityRepo() repository2.TaskSimilarityRepository {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.taskSimilarityRepository
}

func (im *InitializerManager) GetServiceReRegistry() *nacos.ServiceRegistryManager {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.serviceRegistry
}

func (im *InitializerManager) IsDBReady() bool {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.mysqlManager != nil && im.mysqlManager.IsReady()
}
