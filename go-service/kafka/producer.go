package kafka

import (
	"encoding/json"
	"go-service/config"
	"go-service/utils"

	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type Producer struct {
	producer sarama.SyncProducer
	logger   *zap.Logger
}

type ProductEvent struct {
	EventType   string  `json:"eventType"`
	ProductID   int     `json:"productId"`
	ProductName string  `json:"productName"`
	ProductPrice float64 `json:"productPrice"`
}

func NewProducer() (*Producer, error) {
	logger := utils.GetLogger()
	
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	bootstrapServers := config.AppConfig.KafkaBootstrapServers
	if bootstrapServers == "" {
		bootstrapServers = "localhost:9092"
	}

	producer, err := sarama.NewSyncProducer([]string{bootstrapServers}, config)
	if err != nil {
		logger.Error("Failed to create Kafka producer", zap.Error(err))
		return nil, err
	}

	logger.Info("Kafka producer created successfully")
	return &Producer{
		producer: producer,
		logger:   logger,
	}, nil
}

func (p *Producer) SendProductCreatedEvent(productID int, productName string, productPrice float64) error {
	event := ProductEvent{
		EventType:   "PRODUCT_CREATED",
		ProductID:   productID,
		ProductName: productName,
		ProductPrice: productPrice,
	}
	return p.sendEvent("product-events", event)
}

func (p *Producer) SendProductUpdatedEvent(productID int, productName string, productPrice float64) error {
	event := ProductEvent{
		EventType:   "PRODUCT_UPDATED",
		ProductID:   productID,
		ProductName: productName,
		ProductPrice: productPrice,
	}
	return p.sendEvent("product-events", event)
}

func (p *Producer) SendProductDeletedEvent(productID int) error {
	event := ProductEvent{
		EventType: "PRODUCT_DELETED",
		ProductID: productID,
	}
	return p.sendEvent("product-events", event)
}

func (p *Producer) sendEvent(topic string, event ProductEvent) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		p.logger.Error("Failed to marshal event", zap.Error(err))
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(eventJSON),
	}

	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		p.logger.Error("Failed to send message", zap.Error(err))
		return err
	}

	p.logger.Info("Event sent successfully",
		zap.String("topic", topic),
		zap.Int32("partition", partition),
		zap.Int64("offset", offset),
		zap.String("eventType", event.EventType))

	return nil
}

func (p *Producer) Close() error {
	return p.producer.Close()
}
