package jwt

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWebSocketTicketIsSingleUse(t *testing.T) {
	store := newWebSocketTickets(time.Minute, time.Now)
	ticket, err := store.issue()
	if err != nil {
		t.Fatal(err)
	}
	if !store.consume(ticket) {
		t.Fatal("valid ticket was rejected")
	}
	if store.consume(ticket) {
		t.Fatal("ticket was accepted more than once")
	}
}

func TestWebSocketTicketExpires(t *testing.T) {
	now := time.Now()
	store := newWebSocketTickets(time.Second, func() time.Time { return now })
	ticket, err := store.issue()
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	if store.consume(ticket) {
		t.Fatal("expired ticket was accepted")
	}
}

func TestWebSocketTicketCanBeConsumedOnlyOnceConcurrently(t *testing.T) {
	store := newWebSocketTickets(time.Minute, time.Now)
	ticket, err := store.issue()
	if err != nil {
		t.Fatal(err)
	}
	var accepted atomic.Int32
	var group sync.WaitGroup
	for range 32 {
		group.Add(1)
		go func() {
			defer group.Done()
			if store.consume(ticket) {
				accepted.Add(1)
			}
		}()
	}
	group.Wait()
	if accepted.Load() != 1 {
		t.Fatalf("accepted = %d, want exactly one", accepted.Load())
	}
}

func TestWebSocketTicketRejectsMalformedValues(t *testing.T) {
	store := newWebSocketTickets(time.Minute, time.Now)
	for _, value := range []string{"", "not-base64", "AQ"} {
		if store.consume(value) {
			t.Errorf("malformed ticket %q was accepted", value)
		}
	}
}
