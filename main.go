// Command atmmi-info-ui serves the unofficial ATM Milano dashboard.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the dashboard shows Europe/Rome times on any host

	"github.com/moebiusmania/atmmi-info-ui/internal/web"
)

//go:embed assets static templates
var files embed.FS

// widgetPrompt is the prompt shown (and copyable) in the "Claude Widgets" card.
//
//go:embed widget_prompt.md
var widgetPrompt string

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	addr := flag.String("addr", ":"+port, "listen address (default from $PORT)")
	dev := flag.Bool("dev", false, "read templates and styles from disk on every request, skip the service worker")
	healthcheck := flag.Bool("healthcheck", false, "probe the local /api/service endpoint and exit (container health check)")
	flag.Parse()

	if *healthcheck {
		if err := probe(*addr); err != nil {
			log.Printf("healthcheck failed: %v", err)
			os.Exit(1)
		}
		return
	}

	var root fs.FS = files
	if *dev {
		root = os.DirFS(".")
	}
	sub := func(dir string) fs.FS {
		f, err := fs.Sub(root, dir)
		if err != nil {
			log.Fatal(err)
		}
		return f
	}

	handler, err := web.New(web.Options{
		Templates: sub("templates"),
		Assets:    sub("assets"),
		Static:    sub("static"),
		Dev:       *dev,

		WidgetPrompt: widgetPrompt,
	})
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		// Above the 20 s upstream client timeout, so a slow upstream still gets its error page.
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()
	log.Printf("Listening on %s", *addr)

	<-ctx.Done()
	log.Print("Shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

// probe checks that the local server answers /api/service. It backs the container healthcheck,
// which cannot rely on a shell or curl in the distroless runtime.
func probe(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid address %q: %w", addr, err)
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort(host, port) + "/api/service")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	return nil
}
