// Command server is the lessweb starter.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/erickgonzalesdev/lessweb"
	"github.com/erickgonzalesdev/lessweb/internal/store"
	"github.com/erickgonzalesdev/lessweb/internal/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()

	srv, err := web.New(lessweb.Files, store.Seed())
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("lessweb listening on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}
