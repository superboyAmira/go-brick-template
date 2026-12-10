package runtime

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCloserRunsInReverseOrderAndJoinsErrors(t *testing.T) {
	c := NewCloser()
	var order []string
	c.Add("first", func(_ context.Context) error {
		order = append(order, "first")
		return nil
	})
	c.Add("second", func(_ context.Context) error {
		order = append(order, "second")
		return errors.New("boom")
	})

	err := c.Close()
	if err == nil {
		t.Fatal("expected Close to surface the closer error")
	}
	if len(order) != 2 || order[0] != "second" || order[1] != "first" {
		t.Fatalf("close order = %v, want [second first]", order)
	}
}

func TestCloserCloseContextIsBounded(t *testing.T) {
	c := NewCloser()
	c.Add("slow", func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_ = c.CloseContext(ctx)
	if time.Since(start) > 35*time.Second {
		t.Fatal("CloseContext must bound the shutdown context")
	}
}
