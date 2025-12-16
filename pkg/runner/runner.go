package runner

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
)

// Service represents a service that can be started and stopped
type Service interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Name() string
}

// ServiceRunner orchestrates the startup and shutdown of multiple services
type ServiceRunner struct {
	services []Service
	errChan  chan error
	wg       sync.WaitGroup
}

// New creates a new ServiceRunner
func New() *ServiceRunner {
	return &ServiceRunner{
		services: make([]Service, 0),
		errChan:  make(chan error, 10),
	}
}

// Register adds a service to the runner
func (r *ServiceRunner) Register(service Service) {
	r.services = append(r.services, service)
	slog.Info("Registered service", "name", service.Name())
}

// StartAll starts all registered services concurrently
func (r *ServiceRunner) StartAll(ctx context.Context) error {
	slog.Info("Starting all services", "count", len(r.services))

	for _, service := range r.services {
		r.wg.Add(1)
		go func(s Service) {
			defer r.wg.Done()
			slog.Info("Starting service", "name", s.Name())
			if err := s.Start(ctx); err != nil {
				slog.Error("Service failed", "name", s.Name(), "error", err)
				r.errChan <- fmt.Errorf("service %s failed: %w", s.Name(), err)
			}
		}(service)
	}

	return nil
}

// StopAll stops all registered services in reverse order
func (r *ServiceRunner) StopAll(ctx context.Context) error {
	slog.Info("Stopping all services", "count", len(r.services))

	// Stop services in reverse order
	for i := len(r.services) - 1; i >= 0; i-- {
		service := r.services[i]
		slog.Info("Stopping service", "name", service.Name())
		if err := service.Stop(ctx); err != nil {
			slog.Error("Failed to stop service", "name", service.Name(), "error", err)
			return fmt.Errorf("failed to stop service %s: %w", service.Name(), err)
		}
	}

	slog.Info("All services stopped successfully")
	return nil
}

// Wait blocks until all services have finished or an error occurs
func (r *ServiceRunner) Wait() error {
	// Wait for services in a goroutine
	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()

	// Wait for either completion or error
	select {
	case err := <-r.errChan:
		return err
	case <-done:
		return nil
	}
}

// ErrorChannel returns the error channel for monitoring service failures
func (r *ServiceRunner) ErrorChannel() <-chan error {
	return r.errChan
}
