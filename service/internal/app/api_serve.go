package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/dig"

	"github.com/james730922/wallet/service/internal/config"
	"github.com/james730922/wallet/service/internal/controller"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/infrastructure/observability"
)

func NewApiServe(set apiServeSet) IApiServe {
	return &apiServe{apiServeSet: set, middleware: newGinMiddleware()}
}

type IApiServe interface{ Run(context.Context) error }

type apiServe struct {
	apiServeSet
	middleware *ginMiddleware
	engine     *gin.Engine
}

type apiServeSet struct {
	dig.In
	ApiController *controller.Controller
	Metrics       *observability.Metrics
	Tracing       *observability.Tracing
}

func (a *apiServe) Run(ctx context.Context) error {
	a.engine = gin.New()
	if err := a.engine.SetTrustedProxies(config.Service().GetTrustedProxies()); err != nil {
		return err
	}
	a.globMiddleware()
	a.appRouter()
	address := config.Service().GetApisHTTPAddress()
	logger.SysLog().Infof("serve start [api], at => %s", address)
	server := &http.Server{Addr: address, Handler: a.engine, ReadHeaderTimeout: 5 * time.Second}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	return serveHTTP(ctx, server, listener)
}

// Wait for in-flight handlers before returning to the owner of the DB/Redis pools.
func serveHTTP(ctx context.Context, server *http.Server, listener net.Listener) error {
	stopped := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := server.Shutdown(shutdownCtx); err != nil {
				logger.SysLog().Warnf("http drain failed: %v", err)
				_ = server.Close()
			}
		case <-stopped:
		}
	}()
	err := server.Serve(listener)
	close(stopped)
	<-finished
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (a *apiServe) globMiddleware() {
	a.engine.Use(a.Tracing.Middleware())
	a.engine.Use(a.Metrics.Middleware())
	if config.Log().GetGinLogEnable() {
		a.engine.Use(gin.Logger())
	}
	a.engine.Use(gin.Recovery())
	a.engine.Use(a.middleware.middlewareGenSelfContext)
	a.engine.Use(a.middleware.middlewareTraceInOut)
}

func (a *apiServe) appRouter() {
	a.engine.GET("/livez", a.Metrics.Livez)
	a.engine.GET("/readyz", a.Metrics.Readyz)
	a.engine.GET("/metrics", gin.WrapH(a.Metrics.Handler()))

	anonymous := a.engine.Group("/api")
	anonymous.Use(a.middleware.validateIsSimulator)
	anonymous.POST("/registration", a.ApiController.AuthLogin.Registration)
	anonymous.POST("/login", a.ApiController.AuthLogin.LoginWithPasswd)

	apis := a.engine.Group("/api")
	apis.Use(a.middleware.validateIsSimulator)
	apis.Use(a.ApiController.HttpAuthToken.MiddlewareAuth)
	apis.POST("/logout", a.ApiController.AuthLogin.IdentifierLogout)
	apis.POST("/update-pwd", a.ApiController.AuthLogin.UpdatePasswd)
	apis.GET("/security-passwd/first", a.ApiController.AuthLogin.FirstUseSecurityPasswd)
	apis.POST("/security-passwd/forget", a.ApiController.AuthLogin.ForgetSecurityPasswd)
	apis.POST("/security-passwd/update", a.ApiController.AuthLogin.UpdateSecurityPasswd)
	apis.POST("/security-passwd/identifier", a.ApiController.AuthLogin.SecurityPasswdIdentifier)
	apis.GET("/banks", a.ApiController.Bank.List)
	apis.GET("/deposit", a.ApiController.Deposit.List)
	apis.GET("/deposit/methods", a.ApiController.Deposit.Methods)
	apis.POST("/deposit/order", a.ApiController.Deposit.Order)
	apis.GET("/transaction", a.ApiController.Transaction.List)
	apis.GET("/transaction/detail/:id", a.ApiController.Transaction.Detail)
	apis.POST("/scan-pay/scan", a.ApiController.ScanPay.Scan)
	apis.POST("/scan-pay/pay", a.ApiController.ScanPay.Pay)
	apis.POST("/scan-pay/qrcode", a.ApiController.ScanPay.QRCode)
}
