package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"redditclone/pkg/config"
	"redditclone/pkg/entity"
	"redditclone/pkg/repository/session"
	"redditclone/pkg/repository/user"
	"redditclone/pkg/validator"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

type UserHandler struct {
	UserRepo    user.UserStorage
	SessionRepo session.SessionStorage
}

type JwtUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type JwtSession struct {
	ID string `json:"id"`
}

type JwtUserClaims struct {
	User    JwtUser    `json:"user"`
	Session JwtSession `json:"session"`
	jwt.RegisteredClaims
}

func (u *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	body, _ := io.ReadAll(r.Body)
	r.Body.Close()

	inUser := new(entity.User)
	err := json.Unmarshal(body, inUser)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	validationErrors := validator.ValidateStruct(inUser)
	if len(validationErrors) > 0 {
		customErrors := make([]*ApiCustomError, 0, len(validationErrors))
		for _, validationError := range validationErrors {
			log.Println(validationError)
			customErrors = append(customErrors, &ApiCustomError{
				Msg:      validationError.Cause,
				Location: "body",
				Param:    validationError.Field,
				Value:    validationError.Value,
			})
		}
		WriteErrorsResponse(w, customErrors, http.StatusBadRequest)
		return
	}

	user, err := u.UserRepo.GetByName(r.Context(), inUser.Username)
	if err != nil {
		WriteResponse(w, "user not found", http.StatusUnauthorized)
		return
	}
	log.Printf("User found: %v", user)

	userPassword, _ := hex.DecodeString(user.Password)
	if !checkPassword(userPassword, inUser.Password) {
		WriteResponse(w, "invalid password", http.StatusUnauthorized)
		return
	}

	// Create a session for the user
	ipAddress := strings.Split(r.RemoteAddr, ":")[0]
	session, err := u.SessionRepo.Create(r.Context(), user.ID, ipAddress)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("Created session: %s for user: %s", session.ID, user.Username)

	tokenString, err := createTokenForUser(user, session)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"token": tokenString,
	})
}

func (u *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	body, _ := io.ReadAll(r.Body)
	r.Body.Close()

	user := new(entity.User)
	err := json.Unmarshal(body, user)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	validationErrors := validator.ValidateStruct(user)
	if len(validationErrors) > 0 {
		customErrors := make([]*ApiCustomError, 0, len(validationErrors))
		for _, validationError := range validationErrors {
			log.Println(validationError)
			customErrors = append(customErrors, &ApiCustomError{
				Msg:      validationError.Cause,
				Location: "body",
				Param:    validationError.Field,
				Value:    validationError.Value,
			})
		}
		WriteErrorsResponse(w, customErrors, http.StatusBadRequest)
		return
	}

	_, err = u.UserRepo.GetByName(r.Context(), user.Username)
	if err == nil {
		alreadyExistsError := &ApiCustomError{
			Msg:      "user already exists",
			Location: "body",
			Param:    "username",
			Value:    user.Username,
		}
		WriteErrorsResponse(w, []*ApiCustomError{alreadyExistsError}, http.StatusConflict)
		return
	}

	salt := make([]byte, 8)
	rand.Read(salt)
	user.Password = hex.EncodeToString(hashPassword(salt, user.Password))

	err = u.UserRepo.Create(r.Context(), user)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("User created: %v", user)

	// Create a session for the user
	ipAddress := strings.Split(r.RemoteAddr, ":")[0]
	session, err := u.SessionRepo.Create(r.Context(), user.ID, ipAddress)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("Created session: %s for user: %s", session.ID, user.Username)

	tokenString, err := createTokenForUser(*user, session)
	if err != nil {
		WriteResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"token": tokenString,
	})
}

func hashPassword(salt []byte, plainPassword string) []byte {
	hashedPass := argon2.IDKey([]byte(plainPassword), []byte(salt), 1, 64*1024, 4, 32)
	return append(salt, hashedPass...)
}

func checkPassword(hashedPassword []byte, plainPassword string) bool {
	salt := make([]byte, 8)
	copy(salt, hashedPassword[:8])
	log.Printf("%x", hashedPassword[:8]) // Extract the salt from the hashed password
	newHashedPassword := hashPassword(salt, plainPassword)
	log.Printf("old %x", hashedPassword)    // Log the old hashed password
	log.Printf("new %x", newHashedPassword) // Log the newly hashed password
	return bytes.Equal(newHashedPassword, hashedPassword)
}

func createTokenForUser(user entity.User, session entity.Session) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, JwtUserClaims{
		User: JwtUser{
			ID:       user.ID,
			Username: user.Username,
		},
		Session: JwtSession{
			ID: session.ID,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.TokenTTL)),
		},
	})

	tokenString, err := token.SignedString(config.TokenSecret)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
