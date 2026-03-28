package messaging

import (
	"encoding/json"

	"golang-clean/internal/model"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type Producer[T model.Event] struct {
	Log      *logrus.Logger
	Producer sarama.SyncProducer
	Topic    string
}

func (p *Producer[T]) Send(event T) error {
	if p.Producer == nil {
		p.Log.Warnf("Kafka producer is nil, skip sending event to topic %s", p.Topic)
		return nil
	}

	bytes, err := json.Marshal(event)
	if err != nil {
		p.Log.WithError(err).Error("Failed to marshal event")
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: p.Topic,
		Key:   sarama.StringEncoder(event.GetId()),
		Value: sarama.ByteEncoder(bytes),
	}

	partition, offset, err := p.Producer.SendMessage(msg)
	if err != nil {
		p.Log.WithError(err).Error("Failed to send message to kafka")
		return err
	}

	p.Log.WithFields(logrus.Fields{
		"topic":     p.Topic,
		"partition": partition,
		"offset":    offset,
	}).Info("Message sent to kafka")

	return nil
}
