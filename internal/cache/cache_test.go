package cache

import (
	"context"
	"testing"
	"time"
)

func TestDisabledCache(t *testing.T) {
	c := NewDisabled()
	if c.Enabled() {
		t.Fatal("disabled cache must report Enabled() == false")
	}
	if c.Client() != nil {
		t.Fatal("disabled cache must not expose a Redis client")
	}
	var dest []string
	if c.GetJSON(context.Background(), "key", &dest) {
		t.Fatal("disabled cache GetJSON must return false")
	}
	c.SetJSON(context.Background(), "key", []string{"a"}, time.Second)
	c.Delete(context.Background(), "key")
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("disabled cache Ping error = %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("disabled cache Close error = %v", err)
	}
	if err := c.Publish(context.Background(), "channel", []byte("payload")); err == nil {
		t.Fatal("disabled cache Publish should return an error")
	}
}
