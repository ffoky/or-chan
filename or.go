package or

import (
	"context"
	"sync"
)

func OrChan(chans ...<-chan any) <-chan any {
	orDone := make(chan any)

	var once sync.Once
	closeOnce := func() {
		once.Do(func() {
			close(orDone)
		})
	}

	if len(chans) == 0 {
		defer func() {
			closeOnce()
		}()
		return orDone
	}

	for _, ch := range chans {
		go func() {
			<-ch
			closeOnce()
		}()
	}

	return orDone
}

func OrCtx(ctx context.Context, chans ...<-chan any) <-chan any {
	orDone := make(chan any)

	var once sync.Once
	closeOnce := func() {
		once.Do(func() {
			close(orDone)
		})
	}

	if len(chans) == 0 {
		go func() {
			<-ctx.Done()
			closeOnce()
		}()
		return orDone
	}

	for _, ch := range chans {
		go func() {
			select {
			case <-ch:
			case <-ctx.Done():
			}
			closeOnce()
		}()
	}
	return orDone
}
