// Command site is the blog.thein3rovert.dev web server and static site builder.
//
//	./site -mode build   render static routes + assets to dist/
//	./site -mode serve   serve embedded static routes + assets
//	./site -mode dev     serve from disk with SSE live reload
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"blog.thein3rovert.dev/assets"
	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/config"
	"blog.thein3rovert.dev/internal/routes"
	"blog.thein3rovert.dev/internal/server"
	"blog.thein3rovert.dev/internal/site"
)

func main() {
	mode := flag.String("mode", "serve", "build | serve | dev")
	outDir := flag.String("out", "dist", "output directory (-mode build)")
	flag.Parse()

	switch *mode {
	case "build":
		store, err := site.LoadStore(os.DirFS("content"))
		if err != nil {
			log.Fatalf("load content: %v", err)
		}
		n, err := routes.Build(*outDir, assets.Static(), store)
		if err != nil {
			log.Fatalf("build: %v", err)
		}
		fmt.Printf("built %d pages (%d posts) into %s\n", n, len(store.Posts), *outDir)

	case "dev":
		srv, err := server.New(server.Options{
			Dev:            true,
			Static:         os.DirFS("assets/static"),
			Content:        os.DirFS("content"),
			NowAPIURL:      os.Getenv("NOW_API_URL"),
			GlossaryAPIURL: glossaryAPIURL(),
		})
		if err != nil {
			log.Fatalf("load content: %v", err)
		}
		if err := srv.Watch("assets/static", "content"); err != nil {
			log.Printf("dev: watcher unavailable: %v", err)
		}
		addr := config.Addr()
		log.Printf("dev server listening on http://localhost%s", addr)
		log.Fatal(http.ListenAndServe(addr, srv))

	case "serve":
		srv, err := server.New(server.Options{
			Dev:            false,
			Static:         assets.Static(),
			Content:        content.Embedded(),
			NowAPIURL:      os.Getenv("NOW_API_URL"),
			GlossaryAPIURL: glossaryAPIURL(),
		})
		if err != nil {
			log.Fatalf("load content: %v", err)
		}
		addr := config.Addr()
		httpSrv := &http.Server{
			Addr:              addr,
			Handler:           srv,
			ReadHeaderTimeout: 5 * time.Second,
		}
		log.Printf("serving on %s", addr)
		log.Fatal(httpSrv.ListenAndServe())

	default:
		log.Fatalf("unknown mode %q (want build, serve, or dev)", *mode)
	}
}

func glossaryAPIURL() string {
	if v := os.Getenv("GLOSSARY_API_URL"); v != "" {
		return v
	}
	return os.Getenv("NOW_API_URL")
}
