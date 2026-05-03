package booking

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
)

type testBookingStore struct {
	*ConcurentStore
}

func (s *testBookingStore) Book(b Booking) (Booking, error) {
	booking, err := s.ConcurentStore.Book(b)
	return booking, err
}

func (s *testBookingStore) ListBookings(movieID string) []Booking {
	return s.ConcurentStore.ListBookings(movieID)
}

func (s *testBookingStore) Confirm(ctx context.Context, sessionID string, userID string) (Booking, error) {
	return Booking{}, nil
}

func (s *testBookingStore) Release(ctx context.Context, sessionID string, userID string) error {
	return nil
}

func TestConcurrentBooking_ExactlyOneWins(t *testing.T) {
	store := &testBookingStore{NewConcurentStore()}
	svc := NewService(store)

	const numGoroutines = 100_000 // 100k users trying to book a seat at the same time

	var (
		successes atomic.Int64
		failures  atomic.Int64
		wg        sync.WaitGroup
	)

	wg.Add(numGoroutines)
	for i := range numGoroutines {
		go func(userNum int) {
			defer wg.Done()
			_, err := svc.Book(Booking{
				MovieID: "screen-1",
				SeatID:  "A1",
				UserID:  uuid.New().String(),
			})
			if err == nil {
				successes.Add(1)
			} else {
				failures.Add(1)
			}
		}(i)
	}
	wg.Wait()

	if got := successes.Load(); got != 1 {
		t.Errorf("expected exactly 1 success, got %d", got)
	}
	if got := failures.Load(); got != int64(numGoroutines-1) {
		t.Errorf("expected %d failures, got %d", numGoroutines-1, got)
	}
}
