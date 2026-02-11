package order

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/IBM/sarama"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/transport/dto/queues/order"
	cfgkafka "service-courier/pkg/config"
	"service-courier/pkg/logger"
)

type Consumer struct {
	consumerGroup sarama.ConsumerGroup
	topic         string
	handler       *handler
	log           logger.Logger
	ready         chan struct{}
	wg            sync.WaitGroup
}

func NewConsumer(brokers []string, groupID string, topic string, usecase usecase, log logger.Logger) (*Consumer, error) {
	config := cfgkafka.NewConfig()

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, err
	}

	ready := make(chan struct{})
	handler := &handler{
		usecase: usecase,
		log:     log,
		ready:   ready,
	}

	return &Consumer{
		consumerGroup: consumerGroup,
		topic:         topic,
		handler:       handler,
		log:           log,
		ready:         ready,
	}, nil
}

func (c *Consumer) Start(ctx context.Context) error {
	var lastErr error

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case <-ctx.Done():
				c.log.Info("context cancelled")
				lastErr = ctx.Err()
				return
			default:
				if err := c.consumerGroup.Consume(ctx, []string{c.topic}, c.handler); err != nil {
					c.log.Error("error consuming from Kafka", logger.NewField("error", err))
					lastErr = err
				}
				if ctx.Err() != nil {
					lastErr = ctx.Err()
					return
				}
			}
		}
	}()

	c.log.Info("kafka consumer started", logger.NewField("topic", c.topic))

	return lastErr
}

func (c *Consumer) Ready() <-chan struct{} {
	return c.ready
}

func (c *Consumer) Close() error {
	c.log.Info("closing Kafka consumer")
	err := c.consumerGroup.Close()
	c.wg.Wait()
	return err
}

type handler struct {
	usecase usecase
	log     logger.Logger

	ready     chan struct{}
	readyOnce sync.Once
}

func (h *handler) Setup(sarama.ConsumerGroupSession) error {
	h.log.Info("Consumer session setup")
	h.readyOnce.Do(func() {
		close(h.ready)
	})
	return nil
}

func (h *handler) Cleanup(sarama.ConsumerGroupSession) error {
	h.log.Info("Consumer session cleanup")
	return nil
}

func (h *handler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case dtoMessage, ok := <-claim.Messages():
			if !ok {
				h.log.Info("Message channel closed")
				return nil
			}

			h.log.Debug("Received message",
				logger.NewField("topic", dtoMessage.Topic),
				logger.NewField("partition", int(dtoMessage.Partition)),
				logger.NewField("offset", dtoMessage.Offset),
			)

			ctx := sess.Context()
			if err := h.processMessage(ctx, dtoMessage); err != nil {
				h.log.Error("Failed to process message",
					logger.NewField("error", err),
					logger.NewField("offset", dtoMessage.Offset),
				)
				continue
			}

			sess.MarkMessage(dtoMessage, "")

		case <-sess.Context().Done():
			return nil
		}
	}
}

func (h *handler) processMessage(ctx context.Context, dtoMessage *sarama.ConsumerMessage) error {
	var msg order.Message
	err := json.Unmarshal(dtoMessage.Value, &msg)
	if err != nil {
		h.log.Error("order handler: received bad message:",
			logger.NewField("error", err),
			logger.NewField("value", string(dtoMessage.Value)),
		)
		return err
	}

	event := entities.Order{
		OrderID:   msg.OrderID,
		Status:    vo.OrderStatus(msg.Status),
		CreatedAt: msg.CreatedAt,
	}

	return h.usecase.Process(ctx, event)
}
