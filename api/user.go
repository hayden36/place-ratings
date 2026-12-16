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

func authenticateUser(w http.ResponseWriter, request *http.Request) (AuthenticationRequest, error) {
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
		w.WriteHeader(401)
		err := errors.New("failed turnstile challenge")
		log.Printf("%s: %+v\n", err, cfResult)
		w.Write(nil)
		return AuthenticationRequest{}, err
	}
	return authenticationRequest, nil

}

func (s *Server) getAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.q.GetAllUsers(r.Context())
	if err != nil {
		log.Println(err)
		return
	}
	writeJSON(w, users)
}

type AuthenticationRequest struct {
	Username            string `json:"username"`
	Password            string `json:"password"`
	CfTurnstileResponse string `json:"turnstile_response"`
}

func (s *Server) logInUser(w http.ResponseWriter, request *http.Request) {
	authenticationRequest, err := authenticateUser(w, request)
	if err != nil {
		log.Println(err)
		return
	}

	user, err := s.q.GetUserByUsername(request.Context(), authenticationRequest.Username)
	if err != nil {
		// meaning the username does not exist
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		log.Printf("logInUser: %v", err)
		return
	}
	hashErr := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(authenticationRequest.Password))
	if hashErr != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("logInUser: %v", hashErr)
		return
	}

	key := make([]byte, 10)
	_, _ = rand.Read(key)
	sessionId := fmt.Sprintf("%x", key)

	cookie := http.Cookie{
		Name:     "session",
		Value:    sessionId,
		Expires:  time.Now().AddDate(0, 0, 2),
		Secure:   false,
		HttpOnly: true,
		Path:     "/",
		Domain:   "localhost",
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
		log.Println(err)
		return
	}
	jsonData, err := json.Marshal(cookie)
	if err != nil {
		log.Println(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func (s *Server) registerUser(w http.ResponseWriter, request *http.Request) {
	authenticationRequest, err := authenticateUser(w, request)
	if err != nil {
		log.Println(err)
		return
	}

	if len(authenticationRequest.Password) > 72 {
		authenticationRequest.Password = authenticationRequest.Password[0:72]
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(authenticationRequest.Password), 14)
	if err != nil {
		log.Printf("%s\n", err)
		return
	}

	userErr := s.q.InsertUser(request.Context(), db.InsertUserParams{
		Username:     authenticationRequest.Username,
		PasswordHash: string(hash),
	})
	if userErr != nil {
		log.Println(userErr)
		return
	}

	w.WriteHeader(200)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("ok"))
}

func (s *Server) getUserById(w http.ResponseWriter, r *http.Request) {

	userId, parseErr := strconv.ParseInt(r.PathValue("userId"), 10, 32)
	if parseErr != nil {
		log.Println(parseErr)
		return
	}
	user, err := s.q.GetUserById(r.Context(), int32(userId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			writeJSON(w, map[string]string{"error": "User not found."})
			return
		}
		log.Println(err)
		return
	}
	w.WriteHeader(http.StatusOK)
	writeJSON(w, user)
}

func (s *Server) getCurrentUser(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, map[string]string{"error": "invalid session cookie"})
		return
	}

	user, err := s.q.GetUserBySessionId(r.Context(), cookie.Value)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]string{"error": "invalid session cookie"})
			return
		}
		log.Println(err)
		return
	}
	writeJSON(w, user)
}
