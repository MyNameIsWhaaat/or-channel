package or

import (
	"testing"
	"time"
)

func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func TestOr_ZeroChannels(t *testing.T) {
	if got := Or(); got != nil {
		t.Fatalf("Or() = %v, want nil", got)
	}
}

func TestOr_OneChannel_ReturnsSameChannel(t *testing.T) {
	c := make(chan interface{})
	if got := Or(c); got != c {
		t.Fatalf("Or(c) should return the same channel")
	}
}

func TestOr_ClosesWhenAnyInputDone(t *testing.T) {
	start := time.Now()

	<-Or(
		sig(300*time.Millisecond),
		sig(100*time.Millisecond),
		sig(500*time.Millisecond),
	)

	elapsed := time.Since(start)
	if elapsed > 220*time.Millisecond {
		t.Fatalf("Or closed too late: %v", elapsed)
	}
}

func TestOr_WithAlreadyClosedChannel(t *testing.T) {
	closedCh := make(chan interface{})
	close(closedCh)

	select {
	case <-Or(sig(1*time.Second), closedCh, sig(1*time.Second)):
	case <-time.After(50 * time.Millisecond):
		t.Fatal("Or did not close immediately for already closed channel")
	}
}

func TestOr_ManyChannels(t *testing.T) {
	channels := make([]<-chan interface{}, 0, 20)
	for i := 0; i < 19; i++ {
		channels = append(channels, sig(1*time.Second))
	}
	channels = append(channels, sig(30*time.Millisecond))

	select {
	case <-Or(channels...):
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Or did not close in time for many channels")
	}
}

func ExampleOr() {
	start := time.Now()

	<-Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1200*time.Millisecond),
	)

	_ = time.Since(start)
}
