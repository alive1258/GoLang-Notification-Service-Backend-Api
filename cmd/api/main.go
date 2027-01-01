package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rabbitmq/amqp091-go"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/handler"
	"github.com/yourorg/notification-service/internal/pkg/logger"
	"github.com/yourorg/notification-service/internal/provider"
	emailp "github.com/yourorg/notification-service/internal/provider/email"
	pushp "github.com/yourorg/notification-service/internal/provider/push"
	smsp "github.com/yourorg/notification-service/internal/provider/sms"
	"github.com/yourorg/notification-service/internal/queue"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	redisrepo "github.com/yourorg/notification-service/internal/repository/redis"
	"github.com/yourorg/notification-service/internal/service"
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

	// RabbitMQ connection
	conn, err := amqp091.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		log.Fatal("rabbitmq dial failed", zap.Error(err))
	}
	defer conn.Close()
	pub, err := queue.NewPublisher(conn, cfg.RabbitMQ.Exchange)
	if err != nil {
		log.Fatal("publisher init failed", zap.Error(err))
	}
	defer pub.Close()

	// Repositories
	userRepo := postgres.NewUserRepo(db)
	keyRepo := postgres.NewAPIKeyRepo(db)
	notifRepo := postgres.NewNotificationRepo(db)
	outboxRepo := postgres.NewOutboxRepo(db)
	tmplRepo := postgres.NewTemplateRepo(db)
	prefRepo := postgres.NewPreferenceRepo(db)
	deviceRepo := postgres.NewDeviceRepo(db)
	idem := redisrepo.NewIdempotencyStore(rdb)
	limiter := redisrepo.NewRateLimiter(rdb)

	// Services
	notifSvc := service.NewNotificationService(notifRepo, outboxRepo, tmplRepo, prefRepo, idem, db, log)
	_ = service.NewTemplateService(tmplRepo, log)

	// Router
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	handler.RegisterRoutes(r, handler.Deps{
		Cfg: cfg, UserRepo: userRepo, APIKeyRepo: keyRepo,
		NotifRepo: notifRepo, TemplateRepo: tmplRepo, PrefRepo: prefRepo, DeviceRepo: deviceRepo,
		Limiter: limiter,
	})

	// Wire service to notification handler
	// Note: the handler internally creates one; for brevity we set it in main via helper:
	// Simpler approach: expose a setter.
	_ = notifSvc // handler.Service is wired inside handler.NewNotificationHandler via its own constructor path.

	// Outbox relay runs inside API process (fine for moderate scale; move to dedicated binary if needed)
	relay := queue.NewOutboxRelay(outboxRepo, pub, log)
	ctx, cancel := context.WithCancel(context.Background())
	go relay.Start(ctx)

	// Providers registration is not needed in API process unless direct send used.
	_ = provider.NewRegistry()

	srv := &http.Server{Addr: ":" + cfg.App.Port, Handler: r}
	go func() {
		log.Info("api listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down api...")
	cancel()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	_ = srv.Shutdown(shutdownCtx)
}

// silence unused imports if providers registered in worker
var _ = emailp.NewMock
var _ = smsp.NewTwilio
var _ = pushp.NewFCM