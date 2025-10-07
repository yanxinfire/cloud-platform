package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/yanxinfire/cloud-platform/api/daemonset"
	"github.com/yanxinfire/cloud-platform/api/deployment"
	"github.com/yanxinfire/cloud-platform/api/job"

	"github.com/yanxinfire/cloud-platform/api"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var serverAddr = DefaultAddress

func NewMainCmd(ctx context.Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:  "cloud-platform",
		Long: "cloud-platform",
		RunE: func(cmd *cobra.Command, args []string) error {
			apiServer, err := api.New(
				api.WithAddress(serverAddr),
				api.WithGinGroups(
					deployment.NewDeploymentRouter,
					daemonset.NewDaemonSetRouter,
					job.NewJobRouter,
				))
			if err != nil {
				return errors.Wrap(err, "failed to init API server")
			}
			errCh := make(chan error, 1)
			apiServer.LaunchHTTP(errCh)

			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			sc := make(chan os.Signal, 1)
			signal.Notify(sc, sysSignals...)

			select {
			case err := <-errCh:
				return errors.Wrap(err, "failed to launch API server")
			case <-sc:
				cancel()
				if err := apiServer.Shutdown(ctx); err != nil {
					return errors.Wrap(err, "failed to shut down API server")
				}
				logrus.Infoln("received OS shutdown signal, shutting down cloud-platform gracefully...")
				return nil
			}
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&serverAddr, "addr", serverAddr, "(optional) the address of server")
	return cmd
}
