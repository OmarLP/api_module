package user

import (
	"encoding/json"
	"net/http"
	"net/mail"

	"github.com/OmarLP/api_module/internal/domain"
	"github.com/OmarLP/api_module/internal/middleware"
	"github.com/OmarLP/api_module/pkg/authorization"
	"github.com/OmarLP/api_module/pkg/utils"
)

type (
	Controller func(w http.ResponseWriter, r *http.Request)

	Endpoints struct {
		CreateUser     Controller
		UpdatePassword Controller
		ResetPassword  Controller
		Login          Controller
		Profile        Controller
		RefreshToken   Controller
		Logout         Controller
	}

	Response struct {
		Status int         `json:"status"`
		Data   interface{} `json:"data"`
		Err    string      `json:"error"`
	}
)

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{
		CreateUser:     makeCreateUserEndpoint(s),
		UpdatePassword: makeUpdatePasswordEndpoint(s),
		ResetPassword:  makeResetPasswordEndpoint(s),
		Login:          makeLoginEndpoint(s),
		Profile:        makeProfileEndpoint(s),
		RefreshToken:   makeRefreshTokenEndpoint(s),
		Logout:         makeLogoutEndpoint(s),
	}
}

func makeCreateUserEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req domain.Register
		// validación
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid request format"})
			return
		}

		//
		if req.DocumentNumber == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "document number is required"})
			return
		}

		if req.Email == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "email is required"})
			return
		}

		_, err := mail.ParseAddress(req.Email)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid mail format"})
			return
		}

		user, err := s.CreateUser(req.DocumentNumber, req.Email)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(&Response{Status: 500, Err: err.Error()})
			return
		}

		json.NewEncoder(w).Encode(&Response{Status: 200, Data: user})
	}
}

func makeUpdatePasswordEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var req domain.FirstLogin

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid request format"})
			return
		}

		if req.Email == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "email is required"})
			return
		}

		_, err := mail.ParseAddress(req.Email)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid mail format"})
			return
		}

		if req.Password == "" || req.ConfirmPassword == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "password and confirm password is required"})
			return
		}

		// validar coincidencia del password y su confirmación
		if req.Password != req.ConfirmPassword {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "the passwords do not match"})
			return
		}

		// pasa un struct de firstRegister para verificar en el service si existe email, clave es null y estado = 1
		if err := s.SetFirstPassword(req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: err.Error()})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: "password set successfully"})

	}
}

func makeResetPasswordEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req domain.ForgetPassword
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid format request"})
			return
		}

		if req.DocumentNumber == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "document number is required"})
			return
		}

		if req.Email == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "email is required"})
			return
		}

		_, err := mail.ParseAddress(req.Email)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid mail format"})
			return
		}

		if req.NewPassword == "" || req.ConfirmPassword == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "new password and confirm password is required"})
			return
		}

		// validar coincidencia del password y su confirmación
		if req.NewPassword != req.ConfirmPassword {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "passwords do not match"})
			return
		}

		if err := s.ResetPassword(req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: err.Error()})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: "password successfully reset"})

	}
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

func makeLoginEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			utils.RespondError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var req domain.Login
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid request format"})
			return
		}

		if req.Email == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "email is required"})
			return
		}

		_, err := mail.ParseAddress(req.Email)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&Response{Status: 400, Err: "invalid email format"})
			return
		}

		token, isFirstLogin, err := s.Login(req.Email, req.Password)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(&Response{Status: 401, Err: err.Error()})
			return
		}

		// primer inicio
		if isFirstLogin {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(&Response{
				Status: 200,
				Data: domain.LoginResponse{
					RequiresPasswordSetup: true,
					Email:                 req.Email,
				},
			})
			return
		}

		secure := isHTTPS(r)
		// cookie de acceso, solo si la conexión es segura (https)
		http.SetCookie(w, &http.Cookie{
			Name:     "access_token",
			Value:    token.AccessToken,
			Path:     "/",
			MaxAge:   8 * 3600,
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteStrictMode,
		})

		// si usas refresh token, también guárdalo en cookie HttpOnly
		if token.RefreshToken != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "refresh_token",
				Value:    token.RefreshToken,
				Path:     "/",
				MaxAge:   7 * 24 * 3600, // ajusta según la vigencia de tu refresh token
				HttpOnly: true,
				Secure:   secure,
				SameSite: http.SameSiteStrictMode,
			})
		}

		// inicio regular
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: domain.LoginResponse{
			//AccessToken:           token.AccessToken,
			//RefreshToken:          token.RefreshToken,
			RequiresPasswordSetup: false,
		}})
	}
}

func makeProfileEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		// obtener los claims guardados en authmiddleware
		claims, ok := r.Context().Value(middleware.UserKey).(*authorization.Claim)
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(&Response{Status: 500, Err: "failed to parse user context"})
			return
		}

		profile, err := s.GetProfile(int(claims.UserID))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(&Response{Status: 404, Err: err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: profile})
	}
}

func makeRefreshTokenEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var refreshToken string
		if cookie, err := r.Cookie("refresh_token"); err == nil && cookie.Value != "" {
			refreshToken = cookie.Value
		} else {
			var req domain.RefreshRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
				refreshToken = req.RefreshToken
			}
		}

		if refreshToken == "" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(&Response{Status: 401, Err: "refresh_token is required"})
			return
		}

		tokenResp, err := s.RefreshToken(refreshToken)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(&Response{Status: 401, Err: err.Error()})
			return
		}

		secure := isHTTPS(r)

		if tokenResp.AccessToken != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "access_token",
				Value:    tokenResp.AccessToken,
				Path:     "/",
				MaxAge:   8 * 3600,
				HttpOnly: true,
				Secure:   secure,
				SameSite: http.SameSiteStrictMode,
			})
		}

		if tokenResp.RefreshToken != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "refresh_token",
				Value:    tokenResp.RefreshToken,
				Path:     "/",
				MaxAge:   7 * 24 * 3600,
				HttpOnly: true,
				Secure:   secure,
				SameSite: http.SameSiteStrictMode,
			})
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: "token refreshed"})
	}
}

func makeLogoutEndpoint(s Service) Controller {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var refreshToken string
		if cookie, err := r.Cookie("refresh_token"); err == nil && cookie.Value != "" {
			refreshToken = cookie.Value
		}

		// Si el cuerpo no está vacío, intentamos leer refresh_token de ahí también
		if r.Body != nil {
			var req domain.RefreshRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.RefreshToken != "" {
				refreshToken = req.RefreshToken
			}
		}

		if refreshToken != "" {
			if err := s.Logout(refreshToken); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(&Response{Status: 400, Err: err.Error()})
				return
			}
		}

		secure := isHTTPS(r)

		// Borrar cookie de acceso
		http.SetCookie(w, &http.Cookie{
			Name:     "access_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteStrictMode,
		})

		// Borrar cookie de refresh
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteStrictMode,
		})

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&Response{Status: 200, Data: "session closed successfully"})
	}
}
