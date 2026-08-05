package main

import (
	"flag"
	"log"
	"net/http"
	_ "net/http/pprof"

	"apiopt/internal/api"
)

func main() {
	addr := flag.String("addr", ":8080", "server address")
	flag.Parse()

	api.Register(http.DefaultServeMux)

	log.Printf("listening on %s", *addr)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatal(err)
	}
}
