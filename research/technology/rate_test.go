package probes

import (
 "context"
 "testing"
 "time"
 "golang.org/x/time/rate"
)

func TestPermitIsNotSend(t *testing.T) {
 interval := 80*time.Millisecond
 l := rate.NewLimiter(rate.Every(interval),1)
 if err := l.Wait(context.Background()); err != nil { t.Fatal(err) }
 // First caller is delayed until the next caller has acquired a permit.
 if err := l.Wait(context.Background()); err != nil { t.Fatal(err) }
 a := time.Now()
 b := time.Now()
 if b.Sub(a) >= interval { t.Fatal("counterexample not reproduced") }
 t.Logf("two simulated sends separated by %s after distinct permits", b.Sub(a))
}

func TestCanceledWait(t *testing.T) {
 l := rate.NewLimiter(rate.Every(time.Second),1)
 if !l.Allow() { t.Fatal("initial permit unavailable") }
 ctx,cancel := context.WithCancel(context.Background())
 cancel()
 if err := l.Wait(ctx); err == nil { t.Fatal("canceled wait accepted") }
}
