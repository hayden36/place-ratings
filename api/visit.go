package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	db "github.com/hayden36/place-ratings/database/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Visit struct {
	Rating    *int16  `json:"rating"`
	Content   *string `json:"content"`
	VisitedAt string  `json:"visited_at"`
	FeatureId string  `json:"feature_id"`
}

func (s *Server) getRecentVisits(w http.ResponseWriter, r *http.Request) {
	visits, visitErr := s.q.GetVisits(r.Context(), db.GetVisitsParams{
		Offset: 0,
		Limit:  10,
	})
	if visitErr != nil {
		log.Println(visitErr)
		return
	}
	writeJSON(w, visits)
}

func (s *Server) getVisitById(w http.ResponseWriter, r *http.Request) {
	id, parseErr := strconv.ParseInt(r.PathValue("visitId"), 10, 32)
	if parseErr != nil {
		w.WriteHeader(500)
		writeJSON(w, map[string]string{"error": "invalid visit id"})
		return
	}
	visit, visitErr := s.q.GetVisitByVisitId(r.Context(), int32(id))
	if visitErr != nil {
		if errors.Is(visitErr, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			writeJSON(w, map[string]any{"error": "visit not found"})
			return
		}
		log.Println(visitErr)
		return
	}
	writeJSON(w, visit)
}

func (s *Server) getVisitsByFeatureId(w http.ResponseWriter, r *http.Request) {
	var featureIdRegex = regexp.MustCompile(`^/places/[NWR][0-9]+`)
	if featureIdRegex.MatchString(r.URL.Path) != true {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	placeId, placeErr := s.q.GetPlaceIdFromFeatureId(r.Context(), r.PathValue("featureId"))

	if placeErr != nil {
		if errors.Is(placeErr, pgx.ErrNoRows) {
			writeJSON(w, map[string]string{"error": "invalid feature id"})
			return
		}
		log.Println(placeErr)
		return
	}

	visits, visitErr := s.q.GetVisitsByPlaceId(r.Context(), placeId)
	if visitErr != nil {
		log.Println(visitErr)
		return
	}
	writeJSON(w, visits)
}

func (s *Server) postNewVisit(w http.ResponseWriter, r *http.Request) {

	cookie, cookieErr := r.Cookie("session")
	if cookieErr != nil {
		log.Println("postNewVisit: no cookie")
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]any{"error": "provide authentication cookie"})
		return
	}

	user, err := s.q.GetUserBySessionId(r.Context(), cookie.Value)
	if err != nil {
		log.Printf("postNewReview: %s\n", err)
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]string{"error:": "unauthorized"})
		return
	}

	var visit Visit
	requestBody, _ := io.ReadAll(r.Body)
	err = json.Unmarshal(requestBody, &visit)
	if err != nil {
		log.Println(err)
		return
	}

	//log.Printf("user: %+v\n", user)
	//log.Printf("visit: %+v\n", visit)

	visitedAtTime, err := time.Parse(time.DateOnly, visit.VisitedAt)
	if err != nil {
		log.Printf("time parse err: %v\n", err)
		return
	}

	if visit.Rating != nil && (*visit.Rating > 5 || *visit.Rating < 1) {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "rating is out of range"})
		return
	}

	err = s.q.InsertVisit(r.Context(), db.InsertVisitParams{
		FeatureID: visit.FeatureId,
		UserID:    user.UserID,
		Rating:    visit.Rating,
		Content:   visit.Content,
		CreatedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
		VisitedAt: pgtype.Date{Time: visitedAtTime, Valid: true},
	})

	if err != nil {
		log.Println(err)
		return
	}
}

func (s *Server) getVisitsByUserId(w http.ResponseWriter, r *http.Request) {
	id, parseErr := strconv.ParseInt(r.PathValue("userId"), 10, 32)
	if parseErr != nil {
		w.WriteHeader(500)
		writeJSON(w, map[string]string{"error": "invalid user id"})
		return
	}

	visits, err := s.q.GetVisitsByUserId(r.Context(), int32(id))

	if err != nil {
		log.Println(err)
		// TODO
		return
	}

	writeJSON(w, visits)

}
