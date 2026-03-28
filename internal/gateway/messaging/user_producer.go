package messaging

import (
	"golang-clean/internal/model"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type UserProducer struct {
	Producer[*model.UserEvent]
}

func NewUserProducer(producer sarama.SyncProducer, log *logrus.Logger) *UserProducer {
	return &UserProducer{
		Producer: Producer[*model.UserEvent]{
			Log:      log,
			Producer: producer,
			Topic:    "users",
		},
	}
}
