package server

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os/exec"
	"runtime"

	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/graph"
)

//go:embed web/*
var webFS embed.FS

// Server is the web editor backend.
type Server struct {
	canvas   *canvas.Canvas
	grid     graph.YearGrid
	repoPath string
	repoName string
	port     int
}

// New creates a new web editor server.
func New(c *canvas.Canvas, grid graph.YearGrid, repoPath, repoName string, port int) *Server {
	return &Server{
		canvas:   c,
		grid:     grid,
		repoPath: repoPath,
		repoName: repoName,
		port:     port,
	}
}

// Start starts the server and opens the browser.
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API routes.
	mux.HandleFunc("GET /api/grid", s.handleGetGrid)
	mux.HandleFunc("POST /api/grid", s.handleSetGrid)
	mux.HandleFunc("POST /api/commit", s.handleCommit)
	mux.HandleFunc("POST /api/wipe", s.handleWipe)
	mux.HandleFunc("GET /api/font", s.handleGetFont)
	mux.HandleFunc("GET /api/patterns", s.handleListPatterns)
	mux.HandleFunc("GET /api/patterns/{name}", s.handleGetPattern)
	mux.HandleFunc("GET /api/info", s.handleInfo)

	// Static files.
	webContent, err := fs.Sub(webFS, "web")
	if err != nil {
		return fmt.Errorf("embedding web files: %w", err)
	}
	mux.Handle("/", http.FileServer(http.FS(webContent)))

	addr := fmt.Sprintf("localhost:%d", s.port)
	fmt.Printf("Starting editor at http://%s\n", addr)
	fmt.Println("Press Ctrl+C to stop.")

	// Open browser.
	go openBrowser(fmt.Sprintf("http://%s", addr))

	return http.ListenAndServe(addr, mux)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		_ = cmd.Start()
	}
}
