package service

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

type Serve int

const (
	ServeDemo Serve = iota
)

var (
	serverStrategy = map[Serve]IServer{
		ServeDemo: newServer(),
	}
)

type IServer interface {
	Run(context.Context)
}

func Run(serv Serve) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	obj, ok := serverStrategy[serv]
	if !ok {
		panic("server strategy not found")
	}
	obj.Run(ctx)
}
