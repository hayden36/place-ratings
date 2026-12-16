//go:generate sqlc generate

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	db "github.com/hayden36/place-ratings/database/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Server struct {
	q *db.Queries
}

func (s *Server) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, cookieErr := r.Cookie("session")
		if cookieErr != nil {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"error": "session cookie missing"})
			return
		}

		_, err := s.q.GetUserBySessionId(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				w.WriteHeader(http.StatusUnauthorized)
				writeJSON(w, map[string]string{"error:": "missing session id"})
				return
			}
			log.Printf("AuthenticationMiddleware: %s\n", err)
			w.WriteHeader(500)
			writeJSON(w, map[string]string{"error:": "invalid session id"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	_ = godotenv.Load()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	mux := http.NewServeMux()
	pool, err := pgxpool.New(context.Background(), os.Getenv("POSTGRES_CONNECTION_STRING"))
	if err != nil {
		log.Println(err)
	}
	defer pool.Close()

	srv := Server{q: db.New(pool)}

	mux.Handle("GET /visits", http.HandlerFunc(srv.getRecentVisits))
	mux.Handle("GET /visits/{visitId}", http.HandlerFunc(srv.getVisitById))
	mux.HandleFunc("POST /visits", srv.postNewVisit)
	//mux.HandleFunc("DELETE /visits", srv.deleteVisit)

	mux.Handle("GET /places", http.HandlerFunc(srv.getAllPlaces))
	mux.HandleFunc("GET /places/search", srv.searchPlaces)
	mux.Handle("GET /places/{featureId}", srv.AuthenticationMiddleware(http.HandlerFunc(srv.getPlaceByFeatureId)))
	mux.Handle("GET /places/{featureId}/visits", srv.AuthenticationMiddleware(http.HandlerFunc(srv.getVisitsByFeatureId)))

	mux.Handle("GET /me", srv.AuthenticationMiddleware(http.HandlerFunc(srv.getCurrentUser)))
	mux.HandleFunc("GET /users", srv.getAllUsers)
	mux.HandleFunc("POST /users/login", srv.logInUser)
	mux.HandleFunc("POST /users/register", srv.registerUser)
	mux.HandleFunc("GET /users/{userId}", srv.getUserById)
	mux.Handle("GET /users/{userId}/visits", srv.AuthenticationMiddleware(http.HandlerFunc(srv.getVisitsByUserId)))

	httpSrv := http.Server{
		Addr:         ":8080",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		Handler:      mux,
	}
	log.Printf("Running on %s\n", httpSrv.Addr)
	log.Fatal(httpSrv.ListenAndServe())
}
