package service

import (
	"context"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/app"
	"github.com/james730922/wallet/service/internal/config"
	"github.com/james730922/wallet/service/internal/config/injection"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/infrastructure/observability"
	"github.com/james730922/wallet/service/internal/service/scanpay"
)

func newServer() IServer {
	return &server{}
}

type server struct {
}

func (s server) Run(ctx context.Context) {
	s.preStart()
	s.ginMode()

	logger.SysLog().Infof("[Build Info] %s", getBuildInfo())

	container := injection.New()
	if err := container.Invoke(func(set serveSet) { s.gen(ctx, set) }); err != nil {
		panic(err)
	}
}

func (s server) preStart() {
	config.Start()
	logger.Start()
}

func (s server) ginMode() {
	gin.DisableConsoleColor()
	switch config.Env() {
	case config.EnvTypeProd:
		gin.SetMode(gin.ReleaseMode)
	case config.EnvTypeDev:
		gin.SetMode(gin.TestMode)
	}
}

func (s server) gen(ctx context.Context, set serveSet) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	apiDone := make(chan error, 1)
	jobDone := make(chan struct{})
	go func() { apiDone <- set.ApiServe.Run(ctx) }()
	go func() {
		defer close(jobDone)
		set.ScanPayReconciler.Run(ctx)
	}()
	var serveErr error
	select {
	case <-ctx.Done():
		serveErr = <-apiDone
	case serveErr = <-apiDone:
		cancel()
	}
	// The reconciler checks cancellation between orders; individual SQL I/O is bounded.
	<-jobDone
	shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if err := set.Tracing.Shutdown(shutdownCtx); err != nil {
		logger.SysLog().Warnf("tracing shutdown: %v", err)
	}
	if set.DBSlave != set.DB {
		if err := db.Close(set.DBSlave); err != nil {
			logger.SysLog().Warnf("replica close: %v", err)
		}
	}
	if err := db.Close(set.DB); err != nil {
		logger.SysLog().Warnf("primary close: %v", err)
	}
	if err := set.Redis.Close(); err != nil {
		logger.SysLog().Warnf("redis close: %v", err)
	}
	if serveErr != nil {
		panic(serveErr)
	}
}

type serveSet struct {
	dig.In

	ApiServe          app.IApiServe
	ScanPayReconciler scanpay.IReconciler
	DB                *gorm.DB
	DBSlave           *gorm.DB `name:"dbSlave"`
	Redis             *redis.Client
	Tracing           *observability.Tracing
}
