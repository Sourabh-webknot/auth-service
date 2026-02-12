package handler

import "net/http"

type AuthHandler interface {
	SignUp(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
	Refresh(w http.ResponseWriter, r *http.Request)
}

type HealthHandler interface {
	Health(w http.ResponseWriter, r *http.Request)
}

// Handlers bundles HTTP handlers for route registration. Defined here so routes can depend on handler only (avoids routes → app cycle).
type Handlers struct {
	AuthHandler   AuthHandler
	HealthHandler HealthHandler
}
