package svc

import (
	"fmt"
	"runtime"

	"github.com/streadway/amqp"
	"gorm.io/gorm"
	"service-similarity/internal/config"
	repository2 "service-similarity/internal/database/repository"
	"service-similarity/internal/initializer"
)

type ServiceContext struct {
	Config      config.Config
	Initializer *initializer.InitializerManager
	GSTSlots    chan struct{}
}

func NewServiceContext(c config.Config) *ServiceContext {
	initializer := initializer.NewInitializerManager(c)

	if err := initializer.Initialize(); err != nil {
		panic(err)
	}

	gstWorkers := runtime.GOMAXPROCS(0)
	if gstWorkers < 1 {
		gstWorkers = 1
	}

	return &ServiceContext{
		Config:      c,
		Initializer: initializer,
		GSTSlots:    make(chan struct{}, gstWorkers),
	}
}

// 便捷方法
func (s *ServiceContext) DB() *gorm.DB {
	if s.Initializer.GetMySQLManager() != nil {
		return s.Initializer.GetMySQLManager().DB
	}
	return nil
}

func (s *ServiceContext) RabbitMQ() *amqp.Connection {
	if s.Initializer.GetRabbitMQManager() != nil {
		return s.Initializer.GetRabbitMQManager().Conn
	}
	return nil
}

func (s *ServiceContext) CommonChannel() *amqp.Channel {
	if s.Initializer.GetRabbitMQManager() != nil {
		return s.Initializer.GetRabbitMQManager().CommonChannel
	}
	return nil
}

func (s *ServiceContext) TaskSimilarityRepo() repository2.TaskSimilarityRepository {
	return s.Initializer.GetTaskSimilarityRepo()
}

func (s *ServiceContext) DataLibraryRepo() repository2.DataLibraryRepository {
	return s.Initializer.GetDataLibraryRepo()
}

func (s *ServiceContext) IsDBReady() bool {
	return s.Initializer.IsDBReady()
}

func (s *ServiceContext) SafeDB() (*gorm.DB, error) {
	if s.Initializer.GetMySQLManager() != nil {
		return s.Initializer.GetMySQLManager().SafeDB()
	}
	return nil, fmt.Errorf("数据库未初始化")
}

func (s *ServiceContext) Close() error {
	return s.Initializer.Close()
}
