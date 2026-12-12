package main

import (
	"log"
	"net/http"
)

func main() {
	const filePathRoot = "."
	const port = ":8080"
	mux := http.NewServeMux()

	srv := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	mux.Handle("/app/", http.StripPrefix("/app/", http.FileServer(http.Dir(filePathRoot))))

	mux.HandleFunc("/healthz", handleReadiness)

	log.Printf("Serving files from %s on  port: %s\n", filePathRoot, port)
	log.Fatal(srv.ListenAndServe()) // if error happens it logs

}

func handleReadiness(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}
