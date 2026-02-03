package kafka

import (
	"encoding/json"
	"go-service/config"
	"go-service/utils"

	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type Consumer struct {
	consumer sarama.Consumer
	logger   *zap.Logger
}

type UserEvent struct {
	EventType string `json:"eventType"`
	UserID    int64  `json:"userId"`
	UserName  string `json:"userName"`
	UserEmail string `json:"userEmail"`
}

func NewConsumer() (*Consumer, error) {
	logger := utils.GetLogger()

	bootstrapServers := config.AppConfig.KafkaBootstrapServers
	if bootstrapServers == "" {
		bootstrapServers = "localhost:9092"
	}

	consumer, err := sarama.NewConsumer([]string{bootstrapServers}, nil)
	if err != nil {
		logger.Error("Failed to create Kafka consumer", zap.Error(err))
		return nil, err
	}

	logger.Info("Kafka consumer created successfully")
	return &Consumer{
		consumer: consumer,
		logger:   logger,
	}, nil
}

func (c *Consumer) ConsumeUserEvents() error {
	partitionConsumer, err := c.consumer.ConsumePartition("user-events", 0, sarama.OffsetOldest)
	if err != nil {
		c.logger.Error("Failed to start partition consumer", zap.Error(err))
		return err
	}
	defer partitionConsumer.Close()

	c.logger.Info("Started consuming user events")
	for {
		select {
		case message := <-partitionConsumer.Messages():
			var event UserEvent
			if err := json.Unmarshal(message.Value, &event); err != nil {
				c.logger.Error("Failed to unmarshal event", zap.Error(err))
				continue
			}

			c.handleUserEvent(event)
		case err := <-partitionConsumer.Errors():
			c.logger.Error("Error consuming message", zap.Error(err))
		}
	}
}

func (c *Consumer) handleUserEvent(event UserEvent) {
	c.logger.Info("Received user event", zap.String("eventType", event.EventType))
	
	switch event.EventType {
	case "USER_CREATED":
		c.handleUserCreated(event)
	case "USER_UPDATED":
		c.handleUserUpdated(event)
	case "USER_DELETED":
		c.handleUserDeleted(event)
	default:
		c.logger.Warn("Unknown event type", zap.String("eventType", event.EventType))
	}
}

func (c *Consumer) handleUserCreated(event UserEvent) {
	c.logger.Info("Handling user created event",
		zap.Int64("userId", event.UserID),
		zap.String("userName", event.UserName))
	// Add your business logic here
}

func (c *Consumer) handleUserUpdated(event UserEvent) {
	c.logger.Info("Handling user updated event", zap.Int64("userId", event.UserID))
	// Add your business logic here
}

func (c *Consumer) handleUserDeleted(event UserEvent) {
	c.logger.Info("Handling user deleted event", zap.Int64("userId", event.UserID))
	// Add your business logic here
}

func (c *Consumer) Close() error {
	return c.consumer.Close()
}
