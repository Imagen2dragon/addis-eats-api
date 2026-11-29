package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"github.com/Imagen2dragon/addis-eats-api/internal/validator"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Phone    string `json:"phone" example:"0911223344"`
	Password string `json:"password" example:"almaz-pass-123"`
}

func (in *loginRequest) Normalize() {
	in.Phone = validator.NormalizePhone(in.Phone)
}

func (in loginRequest) Validate(v *validator.Validator) {
	v.Check(in.Phone != "", "phone", "must be provided")
	if in.Phone != "" {
		v.Check(validator.Matches(in.Phone, validator.PhoneRx), "phone", "must be a valid TeleBirr number")
	}
	v.Check(in.Password != "", "password", "must be provided")
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" example:"rt_..."`
}

func (in refreshRequest) Validate(v *validator.Validator) {
	v.Check(in.RefreshToken != "", "refresh_token", "must be provided")
}

func (app *application) issueTokenPair(w http.ResponseWriter, r *http.Request, u user.User) {
	access, err := app.auth.NewAccessToken(u)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	refresh, err := app.tokens.Issue(u.ID)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{
		"data": TokenPayload{
			AccessToken:  access,
			TokenType:    "Bearer",
			ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
			RefreshToken: refresh,
			User: TokenUser{
				ID:   u.ID,
				Role: u.Role,
			},
		},
	})
}

// login godoc
// @Summary      Log in with phone and password
// @Description  Verifies credentials and issues a short-lived JWT access token plus a rotating refresh token.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      loginRequest  true  "Credentials"
// @Success      200   {object}  TokenResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/auth/login [post]
func (app *application) login(w http.ResponseWriter, r *http.Request) {
	var in loginRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	in.Normalize()
	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	u, err := app.users.ByPhone(in.Phone)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			// Spend the same bcrypt work factor so unknown phones are timing-indistinguishable.
			_ = bcrypt.CompareHashAndPassword(user.DummyHash, []byte(in.Password))
			app.invalidCredentials(w)
			return
		}
		app.serverError(w, r, err)
		return
	}

	if !u.PasswordMatches(in.Password) {
		app.invalidCredentials(w)
		return
	}

	app.issueTokenPair(w, r, u)
}

// refresh godoc
// @Summary      Rotate refresh token
// @Description  Exchanges a single-use refresh token for a fresh access and refresh token pair.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      refreshRequest  true  "Refresh token"
// @Success      200   {object}  TokenResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /v1/auth/refresh [post]
func (app *application) refresh(w http.ResponseWriter, r *http.Request) {
	var in refreshRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	rt, err := app.tokens.Lookup(in.RefreshToken)
	if err != nil {
		app.invalidCredentials(w)
		return
	}
	if !rt.ExpiresAt.After(time.Now()) {
		app.tokens.Delete(rt.ID)
		app.invalidCredentials(w)
		return
	}

	app.tokens.Delete(rt.ID)

	u, err := app.users.ByID(rt.UserID)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			app.invalidCredentials(w)
			return
		}
		app.serverError(w, r, err)
		return
	}

	app.issueTokenPair(w, r, u)
}
