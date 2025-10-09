package main

import (
	"context"
	"os"
	"syscall"

	"github.com/yanxinfire/cloud-platform/config"

	"github.com/sirupsen/logrus"
)

var sysSignals = []os.Signal{
	syscall.SIGTERM,
}

func main() {
	err := config.InitConfig(DefaultConfigName)
	if err != nil {
		logrus.Error(err, "failed to init config")
		os.Exit(1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := NewMainCmd(ctx)
	if err := cmd.Execute(); err != nil {
		logrus.Error(err)
		cancel()
		os.Exit(1)
	}
}
