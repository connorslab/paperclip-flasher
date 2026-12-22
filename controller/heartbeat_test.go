package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHeartbeatNeverReadsEmpty(t *testing.T) {
	p := filepath.Join(t.TempDir(), "hb")
	if err := writeHeartbeat(p, time.Unix(1796678446, 0)); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 2000; i++ {
			_ = writeHeartbeat(p, time.Unix(int64(1796678446+i), 0))
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			if b, err := os.ReadFile(p); err != nil || len(b) == 0 {
				t.Fatalf("empty or unreadable heartbeat: %q %v", b, err)
			}
		}
	}
}
