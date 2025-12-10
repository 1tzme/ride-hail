package router

import "net/http"

func setupRideRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/rides", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Ride endpoint"))
	})
	return mux
}
