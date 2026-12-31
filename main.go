package main

import (
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileServerHits atomic.Int32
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

	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidate)
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)

	mux.HandleFunc("POST /admin/reset", cfg.handlerReset)

	log.Printf("Serving files from %s on  port: %s\n", filePathRoot, port)
	log.Fatal(srv.ListenAndServe()) // if error happens it logs

}
