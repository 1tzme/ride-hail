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
	container, err := deps.NewContainer(ctx, config)
	if err != nil {
		return err
	}
	defer container.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	g, gCtx := group.WithContext(ctx)

	// Initialize WebSocket manager and ride event consumer
	wsManager := container.RideApi.GetWebsocketManager()

	rideEventConsumer := container.RideService.NewRideEventConsumer()
	wsManager.WithWriteChannel(rideEventConsumer.WriteChannel())
	rideEventConsumer.SetReadChannel(wsManager.ReadChannel())
	rideEventConsumer.SetAuthService(container.AuthService)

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
		if err := container.RideApi.Start(); err != nil && err != http.ErrServerClosed {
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
		err := container.RideApi.StopServer(ctxWithTimeout)
		if err != nil {
			slog.Error("failed to stop Ride API server", slog.String("error", err.Error()))
			return err
		}

		return nil
	})
	g.Go(func()error{
		container.RideService.StartTicker(gCtx)
		return nil
	})
	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}
