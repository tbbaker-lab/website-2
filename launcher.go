package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

//go:embed site
var embeddedSite embed.FS

func addSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func spaFallback(files http.FileSystem) http.Handler {
	fileServer := http.FileServer(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(r.URL.Path, "/")
		if clean == "" {
			clean = "index.html"
		}

		file, err := files.Open(clean)
		if err == nil {
			_ = file.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}

func openBrowser(url string) {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		command = exec.Command("open", url)
	default:
		command = exec.Command("xdg-open", url)
	}
	_ = command.Start()
}

func main() {
	siteRoot, err := fs.Sub(embeddedSite, "site")
	if err != nil {
		log.Fatalf("Unable to load embedded website: %v", err)
	}

	var listener net.Listener
	var address string
	for port := 4173; port < 4193; port++ {
		address = fmt.Sprintf("127.0.0.1:%d", port)
		listener, err = net.Listen("tcp", address)
		if err == nil {
			break
		}
	}
	if listener == nil {
		log.Fatalf("Unable to start the local Vortex website: %v", err)
	}

	url := "http://" + address
	server := &http.Server{
		Handler:           addSecurityHeaders(spaFallback(http.FS(siteRoot))),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Println()
	fmt.Println("  VORTEX SHOWCASE")
	fmt.Printf("  Running locally at %s\n", url)
	fmt.Println("  Showcase files only — no security tools are executed.")
	fmt.Println("  Close this window to stop the local server.")
	fmt.Println()

	go func() {
		time.Sleep(450 * time.Millisecond)
		openBrowser(url)
	}()

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Vortex Showcase stopped unexpectedly: %v", err)
	}
}
