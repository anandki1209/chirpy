package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileServerHits atomic.Int32
}

func (cfg *apiConfig) middleWareMetricsInc(next http.Handler) http.Handler {
	// returning handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func main() {

	cfg := apiConfig{}
	const filePathRoot = "."
	const port = ":8080"
	mux := http.NewServeMux()

	srv := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	mux.Handle("/app/", http.StripPrefix("/app/", cfg.middleWareMetricsInc(http.FileServer(http.Dir(filePathRoot)))))

	mux.HandleFunc("GET /healthz", handleReadiness)
	mux.HandleFunc("GET /metrics", cfg.writeRequest)

	mux.HandleFunc("POST /reset", cfg.resetCount)

	log.Printf("Serving files from %s on  port: %s\n", filePathRoot, port)
	log.Fatal(srv.ListenAndServe()) // if error happens it logs

}

func handleReadiness(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

// handler that writes number of request to the response
func (cfg *apiConfig) writeRequest(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(fmt.Sprintf("Hits: %d", cfg.fileServerHits.Load())))
}

func (cfg *apiConfig) resetCount(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	cfg.fileServerHits.Store(0)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("server hit reset to 0"))
}
