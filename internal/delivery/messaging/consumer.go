package messaging

import (
	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type ConsumerHandler func(message *sarama.ConsumerMessage) error

type ConsumerGroupHandler struct {
	Log     *logrus.Logger
	Handler ConsumerHandler
}

func (h *ConsumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		h.Log.WithFields(logrus.Fields{
			"topic":     message.Topic,
			"partition": message.Partition,
			"offset":    message.Offset,
		}).Info("Message received")

		if err := h.Handler(message); err != nil {
			h.Log.WithError(err).Error("Failed to handle message")
			continue
		}

		session.MarkMessage(message, "")
	}
	return nil
}
