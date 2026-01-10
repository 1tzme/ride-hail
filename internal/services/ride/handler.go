package ride

import (
	"net/http"
)

type handler struct {
	service RideService
}

func newHandler(service RideService) *handler {
	return &handler{
		service: service,
	}
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) cancel(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) websocket(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
