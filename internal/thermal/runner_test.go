package thermal

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type sourceFunc func(context.Context) ([]Reading, error)

func (f sourceFunc) Read(ctx context.Context) ([]Reading, error) { return f(ctx) }
func testRunner(t *testing.T, source Source) Runner {
	t.Helper()
	g, e := NewGuard(map[string]float64{"cpu": 85}, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	return Runner{Guard: g, Source: source, Interval: 10 * time.Millisecond, ReadTimeout: 20 * time.Millisecond, StopTimeout: time.Second, Duration: time.Second}
}
func reading(v float64) []Reading {
	return []Reading{{SensorID: "cpu", Celsius: v, CapturedAt: time.Now()}}
}
func TestRunnerPreflightFailsClosed(t *testing.T) {
	var started atomic.Bool
	r := testRunner(t, sourceFunc(func(context.Context) ([]Reading, error) { return nil, errors.New("offline") }))
	err := r.Run(context.Background(), func(context.Context) error { started.Store(true); return nil })
	if err == nil || started.Load() {
		t.Fatal("unsafe preflight accepted")
	}
}
func TestRunnerStopsOnHeat(t *testing.T) {
	var calls atomic.Int32
	var stopped atomic.Bool
	r := testRunner(t, sourceFunc(func(context.Context) ([]Reading, error) {
		if calls.Add(1) > 1 {
			return reading(90), nil
		}
		return reading(60), nil
	}))
	err := r.Run(context.Background(), func(ctx context.Context) error { <-ctx.Done(); stopped.Store(true); return ctx.Err() })
	if err == nil || !strings.Contains(err.Error(), "limite térmico") || !stopped.Load() {
		t.Fatalf("err=%v stopped=%v", err, stopped.Load())
	}
}
func TestRunnerStopsOnSensorTimeout(t *testing.T) {
	var calls atomic.Int32
	var stopped atomic.Bool
	r := testRunner(t, sourceFunc(func(ctx context.Context) ([]Reading, error) {
		if calls.Add(1) == 1 {
			return reading(60), nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	err := r.Run(context.Background(), func(ctx context.Context) error { <-ctx.Done(); stopped.Store(true); return ctx.Err() })
	if err == nil || !stopped.Load() {
		t.Fatalf("err=%v stopped=%v", err, stopped.Load())
	}
}
func TestRunnerExternalCancellation(t *testing.T) {
	r := testRunner(t, sourceFunc(func(context.Context) ([]Reading, error) { return reading(60), nil }))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- r.Run(ctx, func(ctx context.Context) error { close(started); <-ctx.Done(); return ctx.Err() })
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestRunnerAlreadyCancelledNeverStarts(t *testing.T) {
	var started atomic.Bool
	r := testRunner(t, sourceFunc(func(context.Context) ([]Reading, error) { return reading(60), nil }))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := r.Run(ctx, func(context.Context) error { started.Store(true); return nil })
	if !errors.Is(err, context.Canceled) || started.Load() {
		t.Fatalf("err=%v started=%v", err, started.Load())
	}
}
func TestRunnerExpiresPriorSampleDuringNextRead(t *testing.T) {
	var calls atomic.Int32
	var stopped atomic.Bool
	g, e := NewGuard(map[string]float64{"cpu": 85}, 300*time.Millisecond)
	if e != nil {
		t.Fatal(e)
	}
	r := Runner{Guard: g, Interval: 20 * time.Millisecond, ReadTimeout: 200 * time.Millisecond, StopTimeout: time.Second, Duration: time.Second, Source: sourceFunc(func(ctx context.Context) ([]Reading, error) {
		if calls.Add(1) == 1 {
			return []Reading{{SensorID: "cpu", Celsius: 60, CapturedAt: time.Now().Add(-220 * time.Millisecond)}}, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	})}
	start := time.Now()
	err := r.Run(context.Background(), func(ctx context.Context) error { <-ctx.Done(); stopped.Store(true); return ctx.Err() })
	elapsed := time.Since(start)
	if err == nil || !stopped.Load() || elapsed >= 180*time.Millisecond {
		t.Fatalf("stale sample did not stop promptly: err=%v stopped=%v elapsed=%v", err, stopped.Load(), elapsed)
	}
}
func TestRunnerDoesNotReportSuccessAfterCancel(t *testing.T) {
	r := testRunner(t, sourceFunc(func(context.Context) ([]Reading, error) { return reading(60), nil }))
	for i := 0; i < 50; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		started := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			done <- r.Run(ctx, func(ctx context.Context) error { close(started); <-ctx.Done(); return nil })
		}()
		<-started
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled workload reported success: %v", err)
		}
	}
}
func TestRunnerPreservesWorkerStopError(t *testing.T) {
	var calls atomic.Int32
	r := testRunner(t, sourceFunc(func(context.Context) ([]Reading, error) {
		if calls.Add(1) > 1 {
			return reading(90), nil
		}
		return reading(60), nil
	}))
	sentinel := errors.New("worker failed to stop")
	err := r.Run(context.Background(), func(ctx context.Context) error { <-ctx.Done(); return sentinel })
	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), "limite térmico") {
		t.Fatalf("lost stop failure: %v", err)
	}
}
