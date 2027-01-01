package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/pkg/logger"
	"github.com/yourorg/notification-service/internal/provider"
	emailp "github.com/yourorg/notification-service/internal/provider/email"
	pushp "github.com/yourorg/notification-service/internal/provider/push"
	smsp "github.com/yourorg/notification-service/internal/provider/sms"
	"github.com/yourorg/notification-service/internal/queue"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	redisrepo "github.com/yourorg/notification-service/internal/repository/redis"
	"github.com/yourorg/notification-service/internal/worker"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.App.LogLevel)
	defer func() { _ = log.Sync() }()

	db, err := postgres.NewDB(cfg.DB)
	if err != nil {
		log.Fatal("db init failed", zap.Error(err))
	}
	rdb := goredis.NewClient(&goredis.Options{Addr: cfg.Redis.Addr, Password: cfg.Redis.Password, DB: cfg.Redis.DB})

	conn, err := amqp.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		log.Fatal("rabbitmq dial failed", zap.Error(err))
	}
	defer conn.Close()
	pub, err := queue.NewPublisher(conn, cfg.RabbitMQ.Exchange)
	if err != nil {
		log.Fatal("publisher init failed", zap.Error(err))
	}
	defer pub.Close()

	// Provider registry — pick provider per config, always register a fallback mock.
	registry := provider.NewRegistry()
	switch cfg.Provider.EmailProvider {
	case "resend":
		registry.Register(emailp.NewResend(cfg.Provider.ResendAPIKey, "no-reply@example.com"))
	case "mock":
		registry.Register(emailp.NewMock("mock-email-1"))
	}
	registry.Register(emailp.NewMock("mock-email-fallback")) // fallback
	switch cfg.Provider.SMSProvider {
	case "twilio":
		registry.Register(smsp.NewTwilio(cfg.Provider.TwilioSID, cfg.Provider.TwilioToken, cfg.Provider.TwilioFrom))
	default:
		registry.Register(smsp.NewMock("mock-sms-1"))
	}
	switch cfg.Provider.PushProvider {
	case "fcm":
		registry.Register(pushp.NewFCM(cfg.Provider.FCMCredentials))
	default:
		registry.Register(pushp.NewMock("mock-push-1"))
	}

	notifRepo := postgres.NewNotificationRepo(db)
	outboxRepo := postgres.NewOutboxRepo(db)
	lock := redisrepo.NewDistributedLock(rdb)

	nw := worker.NewNotificationWorker(notifRepo, pub, registry, log)
	sw := worker.NewSchedulerWorker(notifRepo, pub, lock, log)
	dlq := worker.NewDLQWorker(log)

	ctx, cancel := context.WithCancel(context.Background())

	// Consumers
	emailConsumer, err := queue.NewConsumer(conn, queue.QueueEmail, nw.HandleChannelJob, log)
	if err != nil {
		log.Fatal("email consumer init", zap.Error(err))
	}
	smsConsumer, err := queue.NewConsumer(conn, queue.QueueSMS, nw.HandleChannelJob, log)
	if err != nil {
		log.Fatal("sms consumer init", zap.Error(err))
	}
	pushConsumer, err := queue.NewConsumer(conn, queue.QueuePush, nw.HandleChannelJob, log)
	if err != nil {
		log.Fatal("push consumer init", zap.Error(err))
	}
	dlqConsumer, err := queue.NewConsumer(conn, queue.QueueDLQ, dlq.Handle, log)
	if err != nil {
		log.Fatal("dlq consumer init", zap.Error(err))
	}
	// "created" events come through the same exchange; consume via a dedicated queue
	// For simplicity we route "created" to email exchange and also consume directly.
	// In production, declare a dedicated queue "notifications.created".
	// Here we rely on the outbox relay publishing with routing key "notification.created".
	// Add a small consumer for that:
	createdConsumer, err := newCreatedConsumer(conn, nw, log)
	if err != nil {
		log.Fatal("created consumer init", zap.Error(err))
	}

	_ = emailConsumer.Start(ctx)
	_ = smsConsumer.Start(ctx)
	_ = pushConsumer.Start(ctx)
	_ = dlqConsumer.Start(ctx)
	_ = createdConsumer.Start(ctx)

	// Scheduler
	go sw.Start(ctx)

	// Outbox relay also runs here? No: it runs in API. If API is down, workers stop receiving.
	// For high availability run the relay in both, or as a dedicated deployment. Here it is in API.

	log.Info("worker started",
		zap.String("email", cfg.Provider.EmailProvider),
		zap.String("sms", cfg.Provider.SMSProvider),
		zap.String("push", cfg.Provider.PushProvider))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
	time.Sleep(time.Second)
	log.Info("worker stopped")
}