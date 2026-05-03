package booking

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ConcurentStore struct {
	bookings map[string]Booking
	sessions map[string]string
	sync.RWMutex
}

func NewConcurentStore() *ConcurentStore {
	return &ConcurentStore{
		bookings: map[string]Booking{},
		sessions: map[string]string{},
	}
}

func (s *ConcurentStore) Book(b Booking) (Booking, error) {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.bookings[b.SeatID]; exists {
		return Booking{}, ErrSeatAlreadyBooked
	}

	b.ID = uuid.NewString()
	b.Status = "held"
	b.ExpiresAt = time.Now().Add(2 * time.Minute)

	s.bookings[b.SeatID] = b
	s.sessions[b.ID] = b.SeatID

	return b, nil
}

func (s *ConcurentStore) ListBookings(movieID string) []Booking {
	s.RLock()
	defer s.RUnlock()

	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}

func (s *ConcurentStore) Confirm(ctx context.Context, sessionID string, userID string) (Booking, error) {
	s.Lock()
	defer s.Unlock()

	seatID, ok := s.sessions[sessionID]
	if !ok {
		return Booking{}, ErrSessionNotFound
	}

	booking, ok := s.bookings[seatID]
	if !ok {
		return Booking{}, ErrSessionNotFound
	}

	booking.Status = "confirmed"
	booking.ExpiresAt = time.Time{}
	s.bookings[seatID] = booking

	return booking, nil
}

func (s *ConcurentStore) Release(ctx context.Context, sessionID string, userID string) error {
	s.Lock()
	defer s.Unlock()

	seatID, ok := s.sessions[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	delete(s.sessions, sessionID)
	delete(s.bookings, seatID)

	return nil
}
