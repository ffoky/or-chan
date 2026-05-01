package or

import (
	"context"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestOr_ClosesWhenAnyChanCloses(t *testing.T) {
	start := time.Now()
	done := OrChan(
		newSigChan(200*time.Millisecond),
		newSigChan(50*time.Millisecond),
		newSigChan(300*time.Millisecond),
	)

	select {
	case <-done:
		elapsedTime := time.Since(start)
		assert.Less(t, elapsedTime, 120*time.Millisecond)
	case <-time.After(300 * time.Millisecond):
		t.Fatal("expected OrChan to close after the earliest channel")
	}
}

func newSigChan(after time.Duration) <-chan any {
	c := make(chan any)

	go func() {
		defer close(c)
		time.Sleep(after)
	}()

	return c
}

func TestOr_zeroChans(t *testing.T) {
	done := OrChan()

	select {
	case <-done:
		assert.True(t, true)
	case <-time.After(50 * time.Millisecond):
		t.Fatal("expected done chan to be closed")
	}
}

func TestOrContext_ClosesOnCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	done := OrCtx(ctx, newSigChan(200*time.Millisecond),
		newSigChan(300*time.Millisecond))

	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("expected OrContext to close after ctx cancel")
	}
}
