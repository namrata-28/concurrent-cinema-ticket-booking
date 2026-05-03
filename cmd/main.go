package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/sikozonpc/cinema/internal/adapters/redis"
	"github.com/sikozonpc/cinema/internal/booking"
	"github.com/sikozonpc/cinema/internal/utils"
)

func main() {
	r := chi.NewRouter()

	r.Get("/movies", listMovies)
	r.Get("/healthz", healthHandler)
	r.Handle("/*", http.FileServer(http.Dir("static")))

	rdb, err := redis.NewClient(redisAddr())
	var store booking.BookingStore
	if err != nil {
		log.Printf("warning: redis not available (%v), falling back to in-memory store", err)
		store = booking.NewConcurentStore()
	} else {
		store = booking.NewRedisStore(rdb)
	}

	svc := booking.NewService(store)
	bookingHandler := booking.NewHandler(svc)

	r.Get("/movies/{movieID}/seats", bookingHandler.ListSeats)
	r.Post("/movies/{movieID}/seats/{seatID}/hold", bookingHandler.HoldSeat)
	r.Put("/sessions/{sessionID}/confirm", bookingHandler.ConfirmSession)
	r.Delete("/sessions/{sessionID}", bookingHandler.ReleaseSession)

	log.Println("starting cinema booking server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}

func redisAddr() string {
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		return addr
	}
	return "localhost:6379"
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

var movies = []movieResponse{
	{ID: "3idiots", Title: "3 Idiots", Rows: 6, SeatsPerRow: 8},
	{ID: "rrr", Title: "RRR", Rows: 5, SeatsPerRow: 7},
}

func listMovies(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, movies)
}

type movieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}
