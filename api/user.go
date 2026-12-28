package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	db "github.com/hayden36/place-ratings/database/models"
	"github.com/hayden36/place-ratings/turnstile"
	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type AuthenticationRequest struct {
	Username            string `json:"username"`
	Password            string `json:"password"`
	CfTurnstileResponse string `json:"turnstile_response"`
}

func validateTurnstileToken(w http.ResponseWriter, request *http.Request) (AuthenticationRequest, error) {
	requestBody, err := io.ReadAll(request.Body)
	var authenticationRequest AuthenticationRequest
	jsonErr := json.Unmarshal(requestBody, &authenticationRequest)
	if jsonErr != nil {
		log.Println(jsonErr)
		return AuthenticationRequest{}, jsonErr
	}

	turnstileValidation := turnstile.CfTurnstileSiteVerify{
		Secret:   os.Getenv("TURNSTILE_SECRET_KEY"),
		Response: authenticationRequest.CfTurnstileResponse,
	}
	turnstileValidationJSON, _ := json.Marshal(turnstileValidation)
	turnstileValidationRequest, err := http.NewRequest(http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", bytes.NewReader(turnstileValidationJSON))
	if err != nil {
		log.Println(err)
		return AuthenticationRequest{}, err
	}
	turnstileValidationRequest.Header.Set("Content-Type", "application/json")

	turnstileValidationResponse, err := http.DefaultClient.Do(turnstileValidationRequest)

	if err != nil {
		log.Println(err)
		return AuthenticationRequest{}, err
	}

	defer turnstileValidationResponse.Body.Close()

	var cfResult turnstile.CFTurnstileResponse
	body, err := io.ReadAll(turnstileValidationResponse.Body)
	err = json.Unmarshal(body, &cfResult)

	if !cfResult.Success {
		// fixme
		return AuthenticationRequest{}, fmt.Errorf("%w: %v", turnstile.ErrFailedTurnstile, cfResult.ErrorCodes)
	}
	return authenticationRequest, nil

}

func (s *Server) logInUser(w http.ResponseWriter, request *http.Request) *appError {
	authenticationRequest, err := validateTurnstileToken(w, request)
	if err != nil {
		if errors.Is(err, turnstile.ErrFailedTurnstile) {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "Failed Turnstile challenge",
				ErrorCode:       http.StatusBadRequest,
			}
		}
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error logging in user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	user, err := s.q.GetUserByUsername(request.Context(), authenticationRequest.Username)
	if err != nil {
		// meaning the username does not exist
		if errors.Is(err, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "Invalid credentials",
				ErrorCode:       http.StatusBadRequest,
			}
		}
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	hashErr := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(authenticationRequest.Password))
	if hashErr != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error logging in user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	sessionId := rand.Text()
	us := db.UserSession{
		SessionID: sessionId,
		UserAgent: nil,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().AddDate(0, 0, 7), Valid: true},
	}

	err = s.q.InsertUserSession(request.Context(), db.InsertUserSessionParams{
		SessionID: sessionId,
		UserID:    user.UserID,
		ExpiresAt: pgtype.Timestamptz{
			Time:  time.Now().AddDate(0, 0, 7),
			Valid: true,
		},
	})

	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error logging in user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, us)
	return nil
}

func (s *Server) registerUser(w http.ResponseWriter, request *http.Request) *appError {
	authenticationRequest, err := validateTurnstileToken(w, request)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error registering user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	user, err := s.q.GetUserByUsername(request.Context(), authenticationRequest.Username)

	// meaning the username does not exist
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	if user.Username == authenticationRequest.Username {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "User already exists",
			ErrorCode:       http.StatusConflict,
		}
	}

	if len(authenticationRequest.Password) > 72 {
		authenticationRequest.Password = authenticationRequest.Password[0:72]
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(authenticationRequest.Password), 14)
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error registering user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	userErr := s.q.InsertUser(request.Context(), db.InsertUserParams{
		Username:     authenticationRequest.Username,
		PasswordHash: string(hash),
	})
	// todo: catch if username already exists

	if userErr != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error registering user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write(nil)
	return nil
}

func (s *Server) getAllUsers(w http.ResponseWriter, r *http.Request) *appError {
	users, err := s.q.GetAllUsers(r.Context())
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error retrieving list of users",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, users)
	return nil
}

func (s *Server) getUserById(w http.ResponseWriter, r *http.Request) *appError {

	userId, parseErr := strconv.ParseInt(r.PathValue("userId"), 10, 32)
	if parseErr != nil {
		return &appError{
			UnderlyingError: parseErr,
			UserMessage:     "Error parsing user id",
			ErrorCode:       http.StatusBadRequest,
		}
	}
	user, err := s.q.GetUserById(r.Context(), int32(userId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "User not found",
				ErrorCode:       http.StatusNotFound,
			}
		}
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	writeJSON(w, http.StatusOK, user)
	return nil
}

// todo: maybe this shouldn't be a function. instead, the frontend could handle this
func (s *Server) getCurrentUser(w http.ResponseWriter, r *http.Request) *appError {
	cookie, err := r.Cookie("session")
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "missing session cookie",
			ErrorCode:       http.StatusUnauthorized,
		}
	}

	user, err := s.q.GetUserBySessionId(r.Context(), cookie.Value)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &appError{
				UnderlyingError: err,
				UserMessage:     "invalid session cookie",
				ErrorCode:       http.StatusUnauthorized,
			}
		}
		return &appError{
			UnderlyingError: fmt.Errorf("getCurrentUser: error getting user from session id: %w", err),
			UserMessage:     "internal error",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, user)
	return nil
}

func (s *Server) logoutUser(w http.ResponseWriter, r *http.Request) *appError {

	// cookie should be checked by middleware, so I don't think
	// we need to handle cookie errors here
	cookie, _ := r.Cookie("session")

	user, ok := r.Context().Value(userKey{}).(db.GetUserBySessionIdRow)
	if !ok {
		return &appError{
			UnderlyingError: errors.New("failed to get user from request context"),
			UserMessage:     "Failed to logout user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}

	err := s.q.DeleteUserSession(r.Context(), db.DeleteUserSessionParams{
		SessionID: cookie.Value,
		UserID:    user.UserID,
	})
	if err != nil {
		return &appError{
			UnderlyingError: err,
			UserMessage:     "Error logging out user",
			ErrorCode:       http.StatusInternalServerError,
		}
	}
	writeJSON(w, http.StatusOK, "ok")
	return nil

}
