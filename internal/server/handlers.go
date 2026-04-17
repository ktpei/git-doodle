package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/kevinpei/git-doodle/internal/canvas"
	"github.com/kevinpei/git-doodle/internal/font"
	"github.com/kevinpei/git-doodle/internal/gitops"
	"github.com/kevinpei/git-doodle/internal/pattern"
	"github.com/kevinpei/git-doodle/internal/preview"
)

func (s *Server) handleGetGrid(w http.ResponseWriter, r *http.Request) {
	data, err := s.canvas.ToJSON()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (s *Server) handleSetGrid(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c, err := canvas.FromJSON(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.canvas = c
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleCommit(w http.ResponseWriter, r *http.Request) {
	plans := gitops.BuildCommitPlan(s.canvas, s.grid)
	total := gitops.TotalCommits(plans)

	if total == 0 {
		json.NewEncoder(w).Encode(map[string]string{"status": "no commits to create"})
		return
	}

	if err := gitops.Execute(s.repoPath, plans); err != nil {
		http.Error(w, fmt.Sprintf("commit error: %v", err), http.StatusInternalServerError)
		return
	}

	if err := gitops.Push(s.repoPath); err != nil {
		http.Error(w, fmt.Sprintf("push error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status":  "ok",
		"commits": total,
	})
}

func (s *Server) handleWipe(w http.ResponseWriter, r *http.Request) {
	if err := gitops.Wipe(s.repoPath); err != nil {
		http.Error(w, fmt.Sprintf("wipe error: %v", err), http.StatusInternalServerError)
		return
	}

	s.canvas.Clear()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "wiped"})
}

func (s *Server) handleGetFont(w http.ResponseWriter, r *http.Request) {
	// Serialize the medium font glyphs as a map of char -> 7-row arrays of 5-bool arrays.
	glyphs := make(map[string][7][5]bool)
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .!?-_#:/()+= <>@*"
	for _, ch := range chars {
		g := font.Lookup(ch)
		var rows [7][5]bool
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				rows[row][col] = g.PixelAt(row, col)
			}
		}
		glyphs[string(ch)] = rows
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(glyphs)
}

func (s *Server) handleListPatterns(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pattern.BundledNames())
}

func (s *Server) handleGetPattern(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	p, err := pattern.Load(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	data, err := p.ToJSON()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	active := s.canvas.ActiveCells()
	totalCommits := 0
	for _, c := range active {
		totalCommits += c.Intensity
	}

	info := map[string]any{
		"year":      s.grid.Year,
		"numWeeks":  s.grid.NumWeeks,
		"repoName":  s.repoName,
		"repoPath":  s.repoPath,
		"cells":     len(active),
		"commits":   totalCommits,
		"colors":    preview.LevelColors,
		"profiles":  []string{"realistic", "hardcore", "casual", "weekend"},
		"patterns":  pattern.BundledNames(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

