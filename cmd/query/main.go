// Command query serves POST /search (bm25 | dense | hybrid) and, in batch mode,
// writes TREC run files through the same code path. See docs/ARCHITECTURE.md.
//
// Status: skeleton. Implemented in issue "Go query service: /search with bm25 | dense | hybrid".
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /search", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not implemented yet", http.StatusNotImplemented)
	})

	log.Printf("query service listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
