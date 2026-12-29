package server

import (
	"net/http"

	"github.com/davidkuridza/yarr/src/server/middleware"
)

type AuthProvider interface {
	Middleware(next http.Handler) http.HandlerFunc
	IsAuthenticated(request *http.Request) bool
	Authenticate(rw http.ResponseWriter, request *http.Request, username, password string) bool
	Logout(rw http.ResponseWriter, request *http.Request)
}

type localAuth struct {
	Username string
	Password string
	BasePath string
}

func NewLocalAuthProvider(username, password, basepath string) AuthProvider {
	return &localAuth{Username: username, Password: password, BasePath: basepath}
}

func (a *localAuth) Middleware(next http.Handler) http.HandlerFunc {
	return middleware.LocalAuth(next, a.Username, a.Password, a.BasePath)
}

func (a *localAuth) IsAuthenticated(r *http.Request) bool {
	return middleware.IsAuthenticated(r, a.Username, a.Password)
}

func (a *localAuth) Authenticate(rw http.ResponseWriter, r *http.Request, username, password string) bool {
	if !middleware.StringsEqual(username, a.Username) || !middleware.StringsEqual(password, a.Password) {
		return false
	}
	middleware.Authenticate(rw, r, a.Username, a.Password, a.BasePath)
	return true
}

func (a *localAuth) Logout(rw http.ResponseWriter, r *http.Request) {
	middleware.Logout(rw, r, a.BasePath)
}
