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
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	infra, err := deps.NewInfraDeps(
		deps.WithPublisherConnection(ctx, config),
		deps.WithPostgres(ctx, config),
		deps.WithListenerConnection(ctx, config),
	)
	if err != nil {
		return err
	}
	app, err := deps.NewAppDeps(
		deps.WithAuthService(infra),
		deps.WithDriverService(infra),
	)
	if err != nil {
		return err
	}

	api, err := deps.NewApiDeps(
		deps.WithDriverApi(ctx, app, config),
	)
	slog.Info("DriverRun: API dependencies initialized on port ", slog.Int("port", config.Ports.DriverLocationService))
	if err != nil {
		return err
	}

	g, gCtx := group.WithContext(ctx)

	wsManager := api.DriverApi.GetWebsocketManager()

	matchingService := driver.NewMatchingService(
		infra.Pool,
		sqlc.New(infra.Pool),
		infra.Publisher,
		infra.ListenerConnection,
		app.AuthService,
	)

	wsManager.WithWriteChannel(matchingService.WriteChannel())
	matchingService.WithWsReqCh(wsManager.ReadChannel())
	g.Go(func() error {
		wsManager.StartWrite(gCtx)
		return nil
	})

	g.Go(func() error {
		return matchingService.Start(gCtx)
	})

	g.Go(func() error {
		if err := api.DriverApi.Start(); err != nil && err != http.ErrServerClosed {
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
		wsManager.Shutdown()
		ctxWithTimeout, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		err := api.DriverApi.StopServer(ctxWithTimeout)
		if err != nil {
			slog.Error("failed to stop Driver API server", slog.String("error", err.Error()))
			return err
		}
		err = infra.CloseInfraDeps()
		if err != nil {
			slog.Error("failed to close infra dependencies", slog.String("error", err.Error()))
			return err
		}

		return nil
	})

	if err := g.Wait(); err != nil && err != context.Canceled {
		return err
	}
	return nil
}
