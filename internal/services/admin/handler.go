package admin

import "net/http"

type handler struct {
	service AdminService
}
func newHandler(service AdminService) *handler {
	return &handler{
		service: service,
	}
}

func (h handler) overview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) active(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}
