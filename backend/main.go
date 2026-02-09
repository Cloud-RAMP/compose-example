package main

import (
	"fmt"
	"net/http"
)

type Handler struct{}

// some weird CORS stuff with the frontend

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	h := Handler{}

	s := &http.Server{
		Addr:    ":3000",
		Handler: enableCORS(&h),
	}

	s.ListenAndServe()
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	fmt.Println("Backend got request!")
	w.Write([]byte("HELLO FROM THE BACKEND"))
}
