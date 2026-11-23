package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	db "github.com/hayden36/place-ratings/database/models"
	"github.com/jackc/pgx/v5"
)

type Visit struct {
	Stars *uint8 `json:"stars"`
	Body  string `json:"body"`
	//Date  string `json:"date"`
}

func (s *Server) getRecentVisits(w http.ResponseWriter, r *http.Request) {
	visits, visitErr := s.q.GetAllVisits(r.Context())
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
		writeJSON(w,map[string]string{"error":"invalid visit id"})
		return
	}
	visit, visitErr := s.q.GetVisitById(r.Context(), int32(id))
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
	osmId, parseErr := strconv.ParseUint(r.PathValue("featureId")[1:], 10, 64)
	if parseErr != nil {
		log.Println(parseErr)
		return
	}
	osmType := strings.ToUpper(r.PathValue("featureId")[0:1])

	placeId, placeErr := s.q.GetPlaceIdFromFeatureId(r.Context(), db.GetPlaceIdFromFeatureIdParams{
		OsmType: osmType,
		OsmID:   int64(osmId),
	})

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
		w.WriteHeader(500)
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

	log.Printf("user: %+v\n", user)
	log.Printf("visit: %+v\n", visit)
}
