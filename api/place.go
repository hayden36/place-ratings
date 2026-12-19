package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	db "github.com/hayden36/place-ratings/database/models"
	"github.com/hayden36/place-ratings/nominatim"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func getFeatureFromNominatim(placeId uint64, osmType string) (nominatim.ApiResponse, error) {
	nominatimRequest, nominatimRequestError := http.NewRequest(http.MethodGet, fmt.Sprintf("https://nominatim.openstreetmap.org/lookup?osm_ids=%s%d&format=geojson", osmType, placeId), nil)
	if nominatimRequestError != nil {
		log.Println("malformed request")
		return nominatim.ApiResponse{}, nominatimRequestError
	}
	nominatimRequest.Header.Set("User-Agent", "github.com/hayden36")

	nominatimResponse, nominatimResponseError := http.DefaultClient.Do(nominatimRequest)
	if nominatimResponseError != nil {
		log.Println(nominatimResponseError)
		return nominatim.ApiResponse{}, nominatimResponseError
	}
	defer nominatimResponse.Body.Close()

	if nominatimResponse.StatusCode != 200 {
		log.Printf("nominatim returned %s", nominatimResponse.Status)
	}

	var nominatimApiResponse nominatim.ApiResponse
	body, _ := io.ReadAll(nominatimResponse.Body)
	//log.Printf("%s", body)
	err := json.Unmarshal(body, &nominatimApiResponse)
	if err != nil {
		log.Printf("Unmarshall error: %s", err)
	}

	return nominatimApiResponse, nil

}

func (s *Server) getPlaceByFeatureId(w http.ResponseWriter, r *http.Request) *appError {
	// make sure the placeId is valid
	var featureIdRegex = regexp.MustCompile(`^/places/[NWR][0-9]+`)
	if featureIdRegex.MatchString(r.URL.Path) != true {
		return &appError{
			UnderlyingError: errors.New("featureId did not match request path regex"),
			UserMessage:     "Invalid feature id",
			ErrorCode:       http.StatusBadRequest,
		}
	}
	osmId, parseErr := strconv.ParseUint(r.PathValue("featureId")[1:], 10, 64)
	if parseErr != nil {
		return &appError{
			UnderlyingError: parseErr,
			UserMessage:     "Error parsing feature id",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	osmType := strings.ToUpper(r.PathValue("featureId")[0:1])

	place, err := s.q.GetPlaceByFeatureId(r.Context(), r.PathValue("featureId"))

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// add the place if the feature id was not found in the database
			nominatimFeature, err := getFeatureFromNominatim(osmId, osmType)
			if err != nil {
				return &appError{
					UnderlyingError: err,
					UserMessage:     "Error fetching feature from Nominatim",
					ErrorCode:       http.StatusInternalServerError,
				}
			}

			if len(nominatimFeature.Features) == 0 {
				return &appError{
					UnderlyingError: fmt.Errorf("getPlaceByFeatureId: no features returned from Nominatim for feature id %v", r.PathValue("featureId")),
					UserMessage:     "Invalid feature id",
					ErrorCode:       http.StatusNotFound,
				}
			}

			place, err = s.q.InsertPlace(r.Context(), db.InsertPlaceParams{
				OsmType:     osmType,
				OsmID:       nominatimFeature.Features[0].Properties.OsmID,
				Type:        nominatimFeature.Features[0].Properties.Type,
				Name:        nominatimFeature.Features[0].Properties.Name,
				DisplayName: &nominatimFeature.Features[0].Properties.DisplayName,
				Address:     nominatimFeature.Features[0].Properties.Address,
				Lon:         float64(nominatimFeature.Features[0].Geometry.Coordinates[0]),
				Lat:         float64(nominatimFeature.Features[0].Geometry.Coordinates[1]),
				ExpiresAt:   pgtype.Timestamptz{Time: time.Now().AddDate(0, 0, 7), Valid: true},
			})
			if err != nil {
				return &appError{
					UnderlyingError: err,
					UserMessage:     "Internal error",
					ErrorCode:       http.StatusInternalServerError,
				}
			}
		} else {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "Internal error",
				ErrorCode:       http.StatusInternalServerError,
			}
		}
	}
	writeJSON(w, http.StatusOK, place)
	return nil
}

func (s *Server) getAllPlaces(w http.ResponseWriter, request *http.Request) *appError {
	places, err := s.q.GetAllPlaces(request.Context())
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error retrieving places",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, places)
	return nil
}

func (s *Server) searchPlaces(w http.ResponseWriter, request *http.Request) *appError {
	var places nominatim.ApiResponse
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=geojson&addressdetails=1", url.QueryEscape(request.URL.Query().Get("q"))), nil)

	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error sending request to OpenStreetMap",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	//req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "github.com/hayden36")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Erroring sending request to OpenStreetMap",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &places)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error receiving data from OpenStreetMap",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	writeJSON(w, http.StatusOK, places)
	return nil
}
