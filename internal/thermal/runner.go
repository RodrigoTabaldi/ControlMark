package thermal

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Source must honor cancellation and return actual acquisition timestamps.
// An adapter unable to meet this contract must not be used for stress testing.
type Source interface {
	Read(context.Context) ([]Reading, error)
}
type Work func(context.Context) error
type Runner struct {
	Guard       *Guard
	Source      Source
	Interval    time.Duration
	ReadTimeout time.Duration
	StopTimeout time.Duration
	Duration    time.Duration
}

var ErrStopTimeout = errors.New("carga não confirmou encerramento após cancelamento")

func (r Runner) validate() error {
	if r.Guard == nil || r.Source == nil || r.Interval <= 0 || r.ReadTimeout <= 0 || r.StopTimeout <= 0 || r.Duration <= 0 || r.Duration > 5*time.Minute || r.Interval+r.ReadTimeout > r.Guard.maxAge {
		return fmt.Errorf("configuração de proteção inválida")
	}
	return nil
}
func (r Runner) read(ctx context.Context, previousDeadline time.Time) (time.Time, error) {
	if err := ctx.Err(); err != nil {
		return time.Time{}, err
	}
	readCtx, cancel := context.WithTimeout(ctx, r.ReadTimeout)
	defer cancel()
	if !previousDeadline.IsZero() {
		var deadlineCancel context.CancelFunc
		readCtx, deadlineCancel = context.WithDeadline(readCtx, previousDeadline)
		defer deadlineCancel()
	}
	type result struct {
		readings []Reading
		err      error
	}
	ch := make(chan result, 1)
	go func() { v, e := r.Source.Read(readCtx); ch <- result{v, e} }()
	select {
	case <-readCtx.Done():
		return time.Time{}, fmt.Errorf("leitura térmica interrompida: %w", readCtx.Err())
	case x := <-ch:
		if x.err != nil {
			return time.Time{}, fmt.Errorf("sensor indisponível: %w", x.err)
		}
		now := time.Now()
		if !previousDeadline.IsZero() && !now.Before(previousDeadline) {
			return time.Time{}, errors.New("leitura térmica anterior venceu")
		}
		if err := r.Guard.Check(now, x.readings); err != nil {
			return time.Time{}, err
		}
		var expires time.Time
		for _, reading := range x.readings {
			if _, required := r.Guard.required[reading.SensorID]; required {
				deadline := reading.CapturedAt.Add(r.Guard.maxAge)
				if expires.IsZero() || deadline.Before(expires) {
					expires = deadline
				}
			}
		}
		if !expires.After(now) {
			return time.Time{}, errors.New("leitura térmica vencida")
		}
		return expires, nil
	}
}

// Run is an internal prototype. The workload must honor context cancellation.
// A stop timeout is an error, not a guarantee that an uncooperative workload stopped.
func (r Runner) Run(ctx context.Context, work Work) error {
	if err := r.validate(); err != nil {
		return err
	}
	if work == nil {
		return errors.New("carga ausente")
	}
	expires, err := r.read(ctx, time.Time{})
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !time.Now().Before(expires) {
		return errors.New("leitura térmica anterior venceu")
	}
	runCtx, cancel := context.WithTimeout(ctx, r.Duration)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- work(runCtx) }()
	ticker := time.NewTicker(r.Interval)
	defer ticker.Stop()
	watchdog := time.NewTimer(time.Until(expires))
	defer watchdog.Stop()
	stop := func(cause error) error {
		cancel()
		timer := time.NewTimer(r.StopTimeout)
		defer timer.Stop()
		select {
		case stopErr := <-done:
			if stopErr != nil && !errors.Is(stopErr, context.Canceled) && !errors.Is(stopErr, context.DeadlineExceeded) {
				return errors.Join(cause, stopErr)
			}
			return cause
		case <-timer.C:
			return fmt.Errorf("%w: %v", ErrStopTimeout, cause)
		}
	}
	for {
		select {
		case err := <-done:
			if contextErr := runCtx.Err(); contextErr != nil {
				return contextErr
			}
			if !time.Now().Before(expires) {
				return errors.New("leitura térmica anterior venceu")
			}
			return err
		case <-runCtx.Done():
			return stop(runCtx.Err())
		case <-watchdog.C:
			return stop(errors.New("leitura térmica anterior venceu"))
		case <-ticker.C:
			next, err := r.read(runCtx, expires)
			if err != nil {
				return stop(err)
			}
			expires = next
			if !watchdog.Stop() {
				select {
				case <-watchdog.C:
				default:
				}
			}
			watchdog.Reset(time.Until(expires))
		}
	}
}
