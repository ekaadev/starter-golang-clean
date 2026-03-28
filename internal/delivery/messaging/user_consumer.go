package messaging

import (
	"context"
	"encoding/json"

	"golang-clean/internal/model"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type UserConsumer struct {
	Log *logrus.Logger
}

func NewUserConsumer(log *logrus.Logger) *UserConsumer {
	return &UserConsumer{Log: log}
}

func (c *UserConsumer) Consume(consumerGroup sarama.ConsumerGroup, ctx context.Context) {
	handler := &ConsumerGroupHandler{
		Log: c.Log,
		Handler: func(message *sarama.ConsumerMessage) error {
			event := new(model.UserEvent)
			if err := json.Unmarshal(message.Value, event); err != nil {
				c.Log.WithError(err).Error("Failed to unmarshal user event")
				return err
			}

			c.Log.WithFields(logrus.Fields{
				"id":    event.ID,
				"name":  event.Name,
				"email": event.Email,
			}).Info("Received user event")

			return nil
		},
	}

	for {
		if err := consumerGroup.Consume(ctx, []string{"users"}, handler); err != nil {
			c.Log.WithError(err).Error("Error from consumer")
		}

		if ctx.Err() != nil {
			return
		}
	}
}
