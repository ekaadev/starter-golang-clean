package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang-clean/internal/config"
	"golang-clean/internal/delivery/messaging"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)

	consumerGroup := config.NewKafkaConsumerGroup(viperConfig, log)
	defer consumerGroup.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userConsumer := messaging.NewUserConsumer(log)
	go userConsumer.Consume(consumerGroup, ctx)

	log.Info("Worker started, waiting for messages...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down worker...")
	cancel()
	time.Sleep(5 * time.Second)
}
