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
	"ride-hail/internal/services/driver"
	"ride-hail/internal/shared/config"
	"ride-hail/pkg/group"
	"ride-hail/pkg/sqlc"
)

func DriverRun(ctx context.Context, config config.Config) error {
	container, err := deps.NewContainer(ctx, config)
	if err != nil {
		return err
	}
	defer container.Close()

	slog.Info("Driver API initialized", slog.Int("port", config.Ports.DriverLocationService))

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	g, gCtx := group.WithContext(ctx)

	wsManager := container.DriverApi.GetWebsocketManager()

	matchingService := driver.NewMatchingService(
		container.Pool,
		sqlc.New(container.Pool),
		container.Publisher,
		container.ListenerConnection,
		container.AuthService,
	)

	wsManager.WithWriteChannel(matchingService.WriteChannel())
	matchingService.WithWsReqCh(wsManager.ReadChannel())
	g.Go(func() error {
		wsManager.StartWrite(gCtx)
		return nil
	})

	g.Go(func() error {
		matchingService.Start(gCtx)
		return nil
	})

	g.Go(func() error {
		if err := container.DriverApi.Start(); err != nil && err != http.ErrServerClosed {
			slog.Error("Driver API server error", slog.String("error", err.Error()))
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
		err := container.DriverApi.StopServer(ctxWithTimeout)
		if err != nil {
			slog.Error("failed to stop Driver API server", slog.String("error", err.Error()))
			return err
		}
		

		return nil
	})

	if err := g.Wait(); err != nil {
		return err
	}
	return nil
}
