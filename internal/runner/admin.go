package runner

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ride-hail/internal/deps"
	"ride-hail/internal/shared/config"
	"ride-hail/pkg/group"
)

func AdminRun(ctx context.Context, config config.Config) error {
	container, err := deps.NewContainer(ctx, config)
	if err != nil {
		return err
	}
	defer container.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	g, gCtx := group.WithContext(ctx)

	g.Go(func() error {
		if err := container.AdminApi.Start(); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})

	g.Go(func() error {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(c)

		select {
		case <-gCtx.Done():
			return gCtx.Err()
		case sig := <-c:
			slog.Info("shutdown signal received", slog.String("signal", sig.String()))
			cancel()
			return nil
		}
	})

	g.Go(func() error {
		<-gCtx.Done()

		ctxWithTimeout, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		err := container.AdminApi.StopServer(ctxWithTimeout)
		if err != nil {
			slog.Error("failed to stop Admin API server", slog.String("error", err.Error()))
			return err
		}

		return nil
	})

	if err := g.Wait(); err != nil {
		return err
	}
	return nil
}
