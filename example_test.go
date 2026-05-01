package or

import (
	"context"
	"fmt"
	"time"
)

func ExampleOrChan() {
	sig := func(after time.Duration) <-chan any {
		c := make(chan any)
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()

	<-OrChan(
		sig(50*time.Millisecond),
		sig(100*time.Millisecond),
		sig(150*time.Millisecond),
	)

	fmt.Println(time.Since(start) < 80*time.Millisecond)
	// Output: true
}

func ExampleOrCtx() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	never := make(chan any)

	<-OrCtx(ctx, never)

	fmt.Println("done")
	// Output: done
}
