package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

func (s *Server) getRecentVisits(w http.ResponseWriter, r *http.Request) *appError {
	visits, visitErr := s.q.GetVisits(r.Context(), db.GetVisitsParams{
		Offset: 0,
		Limit:  10,
	})
	if visitErr != nil {
		return &appError{
			UnderlyingError: fmt.Errorf("getRecentVisits: error getting visits: %w", visitErr),
			UserMessage:     "Error retrieving visits",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, visits)
	return nil
}

func (s *Server) getVisitById(w http.ResponseWriter, r *http.Request) *appError {
	id, parseErr := strconv.ParseInt(r.PathValue("visitId"), 10, 32)
	if parseErr != nil {
		return &appError{
			UnderlyingError: parseErr,
			UserMessage:     "invalid visit id",
			ErrorCode:       http.StatusBadRequest,
		}
	}
	visit, visitErr := s.q.GetVisitByVisitId(r.Context(), int32(id))
	if visitErr != nil {
		if errors.Is(visitErr, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: visitErr,
				UserMessage:     "Visit not found",
				ErrorCode:       http.StatusNotFound,
			}
		}
		return &appError{
			UnderlyingError: visitErr,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, visit)
	return nil
}

func (s *Server) getVisitsByFeatureId(w http.ResponseWriter, r *http.Request) *appError {
	var featureIdRegex = regexp.MustCompile(`^/places/[NWR][0-9]+`)
	if featureIdRegex.MatchString(r.URL.Path) != true {
		return &appError{
			UnderlyingError: fmt.Errorf("feature id not did match regex: %v", r.URL.Path),
			UserMessage:     "",
			ErrorCode:       http.StatusBadRequest,
		}
	}

	placeId, placeErr := s.q.GetPlaceIdFromFeatureId(r.Context(), r.PathValue("featureId"))

	if placeErr != nil {
		if errors.Is(placeErr, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: placeErr,
				UserMessage:     "Invalid place id",
				ErrorCode:       http.StatusNotFound,
			}
		}
		return &appError{
			UnderlyingError: placeErr,
			UserMessage:     "",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	visits, visitErr := s.q.GetVisitsByPlaceId(r.Context(), placeId)
	if visitErr != nil {
		return &appError{
			UnderlyingError: visitErr,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, visits)
	return nil
}

func (s *Server) postNewVisit(w http.ResponseWriter, r *http.Request) *appError {

	user, ok := r.Context().Value(userKey{}).(db.GetUserBySessionIdRow)
	if !ok {
		return &appError{
			UnderlyingError: errors.New("could not get user from context"),
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	var visit Visit
	requestBody, _ := io.ReadAll(r.Body)
	err := json.Unmarshal(requestBody, &visit)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	//log.Printf("user: %+v\n", user)
	//log.Printf("visit: %+v\n", visit)

	visitedAtTime, err := time.Parse(time.DateOnly, visit.VisitedAt)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error parsing visit time",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	if visit.Rating != nil && (*visit.Rating > 5 || *visit.Rating < 1) {
		return &appError{
			UnderlyingError: errors.New("rating is outside of allowed range"),
			UserMessage:     "Rating is outside of allowed range",
			ErrorCode:       http.StatusBadRequest,
		}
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
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error adding visit",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	w.WriteHeader(http.StatusOK)
	w.Write(nil)
	return nil
}

func (s *Server) deleteVisitById(w http.ResponseWriter, r *http.Request) *appError {
	visitIdString := r.PathValue("visitId")
	visitId, err := strconv.Atoi(visitIdString)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "invalid visitId",
			ErrorCode:       http.StatusNotFound,
		}
	}

	user, ok := r.Context().Value(userKey{}).(db.GetUserBySessionIdRow)
	if !ok {
		return &appError{
			UnderlyingError: errors.New("could not get user from request context"),
			UserMessage:     "Unable to get user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	visit, err := s.q.GetVisitByVisitId(r.Context(), int32(visitId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "invalid visitId",
				ErrorCode:       http.StatusNotFound,
			}
		}
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal Error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	if visit.UserID == user.UserID {
		err := s.q.DeleteVisit(r.Context(), int32(visitId))
		if err != nil {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "Unable to delete visit",
				ErrorCode:       http.StatusInternalServerError,
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write(nil)
	} else {
		return &appError{
			UnderlyingError: errors.New("user does not own specified visit"),
			UserMessage:     "You cannot delete this visit",
			ErrorCode:       http.StatusForbidden,
		}
	}
	return nil
}

func (s *Server) getVisitsByUserId(w http.ResponseWriter, r *http.Request) *appError {
	id, parseErr := strconv.ParseInt(r.PathValue("userId"), 10, 32)
	if parseErr != nil {
		return &appError{
			UnderlyingError: parseErr,
			UserMessage:     "Invalid user id",
			ErrorCode:       http.StatusBadRequest,
		}
	}
	_, err := s.q.GetUserById(r.Context(), int32(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "Invalid user id",
				ErrorCode:       http.StatusNotFound,
			}
		}
	}

	visits, err := s.q.GetVisitsByUserId(r.Context(), int32(id))
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	writeJSON(w, http.StatusOK, visits)
	return nil
}
