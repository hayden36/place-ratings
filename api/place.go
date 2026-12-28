package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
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
		return nominatim.ApiResponse{}, fmt.Errorf("getFeatureFromNominatim: request error: %w", nominatimRequestError)
	}
	nominatimRequest.Header.Set("User-Agent", "github.com/hayden36")

	nominatimResponse, nominatimResponseError := http.DefaultClient.Do(nominatimRequest)
	if nominatimResponseError != nil {
		return nominatim.ApiResponse{}, fmt.Errorf("getFeatureFromNominatim: response error: %w", nominatimResponseError)
	}
	defer nominatimResponse.Body.Close()

	if nominatimResponse.StatusCode != http.StatusOK {
		return nominatim.ApiResponse{}, fmt.Errorf("getFeatureFromNominatim: Nominatim returned %v", nominatimResponse.StatusCode)
	}

	var nominatimApiResponse nominatim.ApiResponse
	body, _ := io.ReadAll(nominatimResponse.Body)
	//log.Printf("%s", body)
	err := json.Unmarshal(body, &nominatimApiResponse)
	if err != nil {
		return nominatim.ApiResponse{}, fmt.Errorf("getFeatureFromNominatim: unmarshal error: %w", err)

	}

	return nominatimApiResponse, nil

}

func (s *Server) getPlaceByFeatureId(w http.ResponseWriter, r *http.Request) *appError {
	// make sure the placeId is valid
	var featureIdRegex = regexp.MustCompile(`^/places/[NWR][0-9]+`)
	if featureIdRegex.MatchString(r.URL.Path) != true {
		return &appError{
			UnderlyingError: errors.New("getPlaceByFeatureId: featureId did not match request path regex"),
			UserMessage:     "Invalid feature id",
			ErrorCode:       http.StatusBadRequest,
		}
	}
	osmId, parseErr := strconv.ParseUint(r.PathValue("featureId")[1:], 10, 64)
	if parseErr != nil {
		return &appError{
			UnderlyingError: fmt.Errorf("getPlaceByFeatureId: error parsing osmId: %w", parseErr),
			UserMessage:     "Error parsing feature id",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	osmType := strings.ToUpper(r.PathValue("featureId")[0:1])

	place, err := s.q.GetPlaceByFeatureId(r.Context(), r.PathValue("featureId"))

	if err != nil || place.ExpiresAt.Time.Before(time.Now()) {
		if errors.Is(err, pgx.ErrNoRows) || place.ExpiresAt.Time.Before(time.Now()) {
			// add the place if the feature id was not found in the database
			nominatimFeature, err := getFeatureFromNominatim(osmId, osmType)
			if err != nil {
				return &appError{
					UnderlyingError: fmt.Errorf("getPlaceByFeatureId: error getting place from Nominatim: %w", err),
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

			newPlace, err := s.q.InsertPlace(r.Context(), db.InsertPlaceParams{
				FeatureID:   fmt.Sprintf("%s%d", osmType, nominatimFeature.Features[0].Properties.OsmID),
				Type:        nominatimFeature.Features[0].Properties.Type,
				Name:        nominatimFeature.Features[0].Properties.Name,
				DisplayName: &nominatimFeature.Features[0].Properties.DisplayName,
				Address:     nominatimFeature.Features[0].Properties.Address,
				Lon:         float64(nominatimFeature.Features[0].Geometry.Coordinates[0]),
				Lat:         float64(nominatimFeature.Features[0].Geometry.Coordinates[1]),
				ExpiresAt:   pgtype.Date(pgtype.Timestamp{Time: time.Now().AddDate(0, 0, 7), Valid: true}),
			})
			if err != nil {
				return &appError{
					UnderlyingError: fmt.Errorf("getPlaceByFeatureId: %w", err),
					UserMessage:     "Internal error",
					ErrorCode:       http.StatusInternalServerError,
				}
			}
			writeJSON(w, http.StatusOK, newPlace)
			return nil
		}

		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, place)

	return nil
}

func (s *Server) getPlaces(w http.ResponseWriter, request *http.Request) *appError {
	query := request.URL.Query()

	sortMethod := query.Get("sort")
	sortMethod = strings.TrimSpace(sortMethod)

	limitKey := query.Get("limit")
	if strings.TrimSpace(limitKey) == "" {
		limitKey = "5"
	}
	limit, err := strconv.ParseUint(limitKey, 10, 32)
	if err != nil || limit > 50 || limit <= 0 {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Invalid `limit` value",
			ErrorCode:       http.StatusBadRequest,
		}
	}

	offsetKey := query.Get("offset")
	if strings.TrimSpace(offsetKey) == "" {
		offsetKey = "0"
	}
	offset, err := strconv.ParseUint(offsetKey, 10, 32)
	if err != nil || offset > 50 || offset < 0 {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Invalid `offset` value",
			ErrorCode:       http.StatusBadRequest,
		}
	}

	// todo: maybe better validation methods
	switch sortMethod {
	case "num_ratings":
		places, err := s.q.GetPlacesSortByNumberOfRatings(request.Context(), 5)
		if err != nil {
			return &appError{
				UnderlyingError: fmt.Errorf("getPlaces: %w", err),
				UserMessage:     "Error retrieving places",
				ErrorCode:       http.StatusInternalServerError,
			}
		}
		writeJSON(w, http.StatusOK, places)
	case "":
		fallthrough
	case "name":
		places, err := s.q.GetAllPlaces(request.Context(), db.GetAllPlacesParams{
			Limit:  int32(limit),
			Offset: int32(offset),
		})
		if err != nil {
			return &appError{
				UnderlyingError: fmt.Errorf("getPlaces: %w", err),
				UserMessage:     "Error retrieving places",
				ErrorCode:       http.StatusInternalServerError,
			}
		}
		writeJSON(w, http.StatusOK, places)
	default:
		return &appError{
			UnderlyingError: nil,
			UserMessage:     "Invalid `sort` value.",
			ErrorCode:       http.StatusBadRequest,
		}
	}

	return nil
}

func (s *Server) searchPlaces(w http.ResponseWriter, request *http.Request) *appError {
	var nominatimPlaces nominatim.ApiResponse
	var places = make([]db.Place, 0)
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=geojson&addressdetails=1", url.QueryEscape(request.URL.Query().Get("q"))), nil)

	if err != nil {
		return &appError{
			UnderlyingError: fmt.Errorf("searchPlaces: error making Nominatim request: %w", err),
			UserMessage:     "Error sending request to OpenStreetMap",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	req.Header.Set("User-Agent", "github.com/hayden36")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return &appError{
			UnderlyingError: fmt.Errorf("searchPlaces: request error: %w", err),
			UserMessage:     "Erroring sending request to OpenStreetMap",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	err = json.Unmarshal(body, &nominatimPlaces)
	if err != nil {
		return &appError{
			UnderlyingError: fmt.Errorf("searchPlaces: unmarshal error: %w", err),
			UserMessage:     "Error parsing data from OpenStreetMap",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	// convert them from Nominatim features to our db.Place types
	for _, v := range nominatimPlaces.Features {
		places = append(places, db.Place{
			Type:        v.Properties.Type,
			Name:        v.Properties.Name,
			DisplayName: &v.Properties.DisplayName,
			Address:     v.Properties.Address,
			Lon:         float64(v.Geometry.Coordinates[0]), // geojson uses lon,lat
			Lat:         float64(v.Geometry.Coordinates[1]),
			FeatureID:   fmt.Sprintf("%s%d", strings.ToUpper(v.Properties.OsmType[:1]), v.Properties.OsmID),
		})
	}

	writeJSON(w, http.StatusOK, places)
	return nil
}
