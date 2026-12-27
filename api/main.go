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
type userKey struct{}

type routeHandler func(w http.ResponseWriter, r *http.Request) *appError

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, cookieErr := r.Cookie("session")
		if cookieErr != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "session cookie missing"})
			return
		}

		user, err := s.q.GetUserBySessionId(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid session id"})
				return
			}
			log.Println(err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			return
		}

		ctx := context.WithValue(r.Context(), userKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type appError struct {
	UnderlyingError error
	UserMessage     string
	ErrorCode       int
}

func (fn routeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := fn(w, r); err != nil {
		//if err.ErrorCode >= 500 {
		log.Printf("%v", err.UnderlyingError)
		//}
		writeJSON(w, err.ErrorCode, map[string]string{"error": err.UserMessage})
		return
	}
}

func main() {
	_ = godotenv.Load()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	mux := http.NewServeMux()

	pool, err := pgxpool.New(context.Background(), os.Getenv("POSTGRES_CONNECTION_STRING"))
	if err != nil {
		log.Fatalln(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	defer pool.Close()

	srv := Server{q: db.New(pool)}

	protectedRoute := func(h http.Handler) http.Handler {
		return srv.requireAuth(h)
	}

	mux.Handle("GET /visits", protectedRoute(routeHandler(srv.getRecentVisits)))
	mux.Handle("GET /visits/{visitId}", protectedRoute(routeHandler(srv.getVisitById)))
	mux.Handle("POST /visits", protectedRoute(routeHandler(srv.postNewVisit)))
	mux.Handle("DELETE /visits/{visitId}", protectedRoute(routeHandler(srv.deleteVisitById)))

	mux.Handle("GET /places", protectedRoute(routeHandler(srv.getPlaces)))
	mux.Handle("GET /places/search", protectedRoute(routeHandler(srv.searchPlaces)))
	mux.Handle("GET /places/{featureId}", protectedRoute(routeHandler(srv.getPlaceByFeatureId)))
	mux.Handle("GET /places/{featureId}/visits", protectedRoute(routeHandler(srv.getVisitsByFeatureId)))

	mux.Handle("GET /me", protectedRoute(routeHandler(srv.getCurrentUser)))
	mux.Handle("GET /users", protectedRoute(routeHandler(srv.getAllUsers)))
	mux.Handle("POST /users/login", routeHandler(srv.logInUser))
	mux.Handle("POST /users/register", routeHandler(srv.registerUser))
	mux.Handle("POST /users/logout", protectedRoute(routeHandler(srv.logoutUser)))
	mux.Handle("GET /users/{userId}", protectedRoute(routeHandler(srv.getUserById)))
	mux.Handle("GET /users/{userId}/visits", protectedRoute(routeHandler(srv.getVisitsByUserId)))

	httpSrv := http.Server{
		Addr:         ":8080",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		Handler:      mux,
	}
	log.Printf("Running on %s\n", httpSrv.Addr)
	log.Fatal(httpSrv.ListenAndServe())
}
