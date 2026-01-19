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

// RideRun initializes and runs the Ride service.
func RideRun(ctx context.Context, config config.Config) error {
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
		deps.WithRideService(infra),
	)
	if err != nil {
		return err
	}

	api, err := deps.NewApiDeps(
		deps.WithRideApi(ctx, app, config),
	)
	if err != nil {
		return err
	}

	g, gCtx := group.WithContext(ctx)

	// Initialize WebSocket manager and ride event consumer
	wsManager := api.RideApi.GetWebsocketManager()

	rideEventConsumer := app.RideService.NewRideEventConsumer()
	wsManager.WithWriteChannel(rideEventConsumer.WriteChannel())
	rideEventConsumer.SetReadChannel(wsManager.ReadChannel())
	rideEventConsumer.SetAuthService(app.AuthService)

	// Start ride event consumer
	g.Go(func() error {
		if err := rideEventConsumer.Start(gCtx); err != nil {
			slog.Error("Ride event consumer error", slog.String("error", err.Error()))
			return err
		}
		return nil
	})

	g.Go(func() error {
		wsManager.StartWrite(gCtx)
		return nil
	})

	g.Go(func() error {
		if err := api.RideApi.Start(); err != nil && err != http.ErrServerClosed {
			slog.Error("Ride API server error", slog.String("error", err.Error()))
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

		wsManager.Shutdown()

		err := api.RideApi.StopServer(ctxWithTimeout)
		if err != nil {
			slog.Error("failed to stop Ride API server", slog.String("error", err.Error()))
			return err
		}

		err = infra.CloseInfraDeps()
		if err != nil {
			slog.Error("failed to close infrastructure dependencies", slog.String("error", err.Error()))
			return err
		}

		return nil
	})

	g.Go(func() error {
		app.RideService.StartTicker(gCtx)
		return nil
	})
	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}
