// Command worker serves the lessweb starter on Cloudflare Workers and Pages.
package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare/kv"

	"github.com/erickgonzalesdev/lessweb"
	"github.com/erickgonzalesdev/lessweb/internal/store"
	"github.com/erickgonzalesdev/lessweb/internal/web"
)

const libraryNamespace = "LIBRARY"
const libraryKey = "notes"

func main() {
	st := store.Seed()
	srv, err := web.New(lessweb.Files, st)
	if err != nil {
		log.Fatal(err)
	}
	workers.Serve(persist(st, srv.Handler()))
}

// requestGate keeps a load, handle, and save together on one isolate.
var requestGate sync.Mutex

func persist(st *store.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestGate.Lock()
		defer requestGate.Unlock()

		ns, ok := loadLibrary(st)
		next.ServeHTTP(w, r)
		if !ok || r.Method != http.MethodPost {
			return
		}
		raw, err := st.Snapshot()
		if err != nil {
			log.Printf("library snapshot: %v", err)
			return
		}
		if err := ns.PutString(libraryKey, string(raw), nil); err != nil {
			log.Printf("library write: %v", err)
		}
	})
}

func loadLibrary(st *store.Store) (ns *kv.Namespace, ok bool) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("library kv: %v", rec)
			ns, ok = nil, false
		}
	}()
	ns, err := kv.NewNamespace(libraryNamespace)
	if err != nil {
		log.Printf("library kv: %v", err)
		return nil, false
	}
	raw, err := ns.GetString(libraryKey, nil)
	if err != nil || raw == "" || raw == "null" || raw == "<null>" {
		if err != nil {
			log.Printf("library read: %v", err)
		}
		return ns, true
	}
	if err := st.Restore([]byte(raw)); err != nil {
		log.Printf("library restore: %v", err)
	}
	return ns, true
}
