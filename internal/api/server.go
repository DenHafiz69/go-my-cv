package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/DenHafiz69/go-my-cv/internal/casepolice"
	"github.com/DenHafiz69/go-my-cv/internal/model"
	"github.com/DenHafiz69/go-my-cv/internal/render"
	"github.com/DenHafiz69/go-my-cv/internal/store"
)

// ServerConfig configures the Go REST API server.
type ServerConfig struct {
	Store    *store.Store
	WebDir   string // Optional built Nuxt static directory (e.g. site/.output/public)
	FontsDir string // Optional local fonts directory (e.g. site/src/assets/fonts)
	Version  string
}

// Server serves the Go REST API and optional static web UI.
type Server struct {
	cfg ServerConfig
	mux *http.ServeMux
}

// NewServer constructs a new HTTP API server.
func NewServer(cfg ServerConfig) *Server {
	s := &Server{
		cfg: cfg,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

// Handler returns the root http.Handler with CORS enabled.
func (s *Server) Handler() http.Handler {
	return corsMiddleware(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)

	// Resume CRUD
	s.mux.HandleFunc("GET /api/resumes", s.handleListResumes)
	s.mux.HandleFunc("POST /api/resumes", s.handleCreateResume)
	s.mux.HandleFunc("GET /api/resumes/{id}", s.handleGetResume)
	s.mux.HandleFunc("PUT /api/resumes/{id}", s.handleUpdateResume)
	s.mux.HandleFunc("DELETE /api/resumes/{id}", s.handleDeleteResume)
	s.mux.HandleFunc("POST /api/resumes/{id}/duplicate", s.handleDuplicateResume)

	// Stored resume rendering / export
	s.mux.HandleFunc("GET /api/resumes/{id}/html", s.handleResumeHTML)
	s.mux.HandleFunc("GET /api/resumes/{id}/pdf", s.handleResumePDF)
	s.mux.HandleFunc("GET /api/resumes/{id}/markdown", s.handleResumeMarkdown)

	// Stateless rendering
	s.mux.HandleFunc("POST /api/render/html", s.handleRenderHTML)
	s.mux.HandleFunc("POST /api/render/pdf", s.handleRenderPDF)

	// Utilities & backup
	s.mux.HandleFunc("POST /api/case-police", s.handleCasePolice)
	s.mux.HandleFunc("GET /api/backup", s.handleExportBackup)
	s.mux.HandleFunc("POST /api/backup", s.handleImportBackup)

	// Local fonts if available
	if s.cfg.FontsDir != "" {
		if info, err := os.Stat(s.cfg.FontsDir); err == nil && info.IsDir() {
			s.mux.Handle("/fonts/", http.StripPrefix("/fonts/", http.FileServer(http.Dir(s.cfg.FontsDir))))
		}
	}

	// Optional static web UI (Oh My CV Nuxt build) or helpful API index
	if s.cfg.WebDir != "" {
		if info, err := os.Stat(s.cfg.WebDir); err == nil && info.IsDir() {
			s.mux.Handle("/", spaHandler(s.cfg.WebDir))
			return
		}
	}
	s.mux.HandleFunc("GET /", s.handleIndex)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func spaHandler(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		target := filepath.Join(dir, clean)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		indexPath := filepath.Join(dir, "index.html")
		if _, err := os.Stat(indexPath); err == nil {
			http.ServeFile(w, r, indexPath)
			return
		}
		fs.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":    "go-my-cv",
		"version": s.cfg.Version,
		"endpoints": []string{
			"GET /api/health",
			"GET /api/resumes",
			"POST /api/resumes",
			"GET /api/resumes/{id}",
			"PUT /api/resumes/{id}",
			"DELETE /api/resumes/{id}",
			"POST /api/resumes/{id}/duplicate",
			"GET /api/resumes/{id}/html",
			"GET /api/resumes/{id}/pdf",
			"GET /api/resumes/{id}/markdown",
			"POST /api/render/html",
			"POST /api/render/pdf",
			"POST /api/case-police",
			"GET /api/backup",
			"POST /api/backup",
		},
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": s.cfg.Version,
	})
}

func (s *Server) handleListResumes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.cfg.Store.List())
}

func (s *Server) handleCreateResume(w http.ResponseWriter, r *http.Request) {
	var in store.CreateInput
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err.Error() != "EOF" {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
	}
	res, err := s.cfg.Store.Create(in)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) handleGetResume(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	res, err := s.cfg.Store.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleUpdateResume(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	var in store.UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	res, err := s.cfg.Store.Update(id, in)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDeleteResume(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	res, err := s.cfg.Store.Delete(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDuplicateResume(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	res, err := s.cfg.Store.Duplicate(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) fontsBase() string {
	if s.cfg.FontsDir != "" {
		if info, err := os.Stat(s.cfg.FontsDir); err == nil && info.IsDir() {
			return "/fonts"
		}
	}
	return ""
}

func (s *Server) handleResumeHTML(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	res, err := s.cfg.Store.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	doc, err := render.RenderHTML(render.HTMLOptions{
		Title:     res.Name,
		Markdown:  res.Markdown,
		CSS:       res.CSS,
		Styles:    res.Styles,
		FontsBase: s.fontsBase(),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(doc))
}

func (s *Server) handleResumePDF(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	res, err := s.cfg.Store.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	pdfBytes, err := render.ExportPDF(r.Context(), render.HTMLOptions{
		Title:    res.Name,
		Markdown: res.Markdown,
		CSS:      res.CSS,
		Styles:   res.Styles,
	}, s.cfg.FontsDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	filename := strings.ReplaceAll(strings.TrimSpace(res.Name), " ", "_")
	if filename == "" {
		filename = fmt.Sprintf("resume_%d", res.ID)
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.pdf"`, filename))
	_, _ = w.Write(pdfBytes)
}

func (s *Server) handleResumeMarkdown(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid resume id")
		return
	}
	res, err := s.cfg.Store.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resume not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(res.Markdown))
}

// RenderRequest is the payload for stateless /api/render/{html,pdf}.
type RenderRequest struct {
	Title    string             `json:"title,omitempty"`
	Markdown string             `json:"markdown"`
	CSS      string             `json:"css,omitempty"`
	Styles   model.ResumeStyles `json:"styles,omitempty"`
}

func (s *Server) handleRenderHTML(w http.ResponseWriter, r *http.Request) {
	var req RenderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	doc, err := render.RenderHTML(render.HTMLOptions{
		Title:     req.Title,
		Markdown:  req.Markdown,
		CSS:       req.CSS,
		Styles:    req.Styles,
		FontsBase: s.fontsBase(),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(doc))
}

func (s *Server) handleRenderPDF(w http.ResponseWriter, r *http.Request) {
	var req RenderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	pdfBytes, err := render.ExportPDF(r.Context(), render.HTMLOptions{
		Title:    req.Title,
		Markdown: req.Markdown,
		CSS:      req.CSS,
		Styles:   req.Styles,
	}, s.cfg.FontsDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="resume.pdf"`)
	_, _ = w.Write(pdfBytes)
}

// CasePoliceRequest is the payload for POST /api/case-police.
type CasePoliceRequest struct {
	Code   string            `json:"code"`
	Ignore []string          `json:"ignore,omitempty"`
	Dict   map[string]string `json:"dict,omitempty"`
}

func (s *Server) handleCasePolice(w http.ResponseWriter, r *http.Request) {
	var req CasePoliceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	res := casepolice.Replace(req.Code, casepolice.Options{
		Ignore: req.Ignore,
		Dict:   req.Dict,
	})
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleExportBackup(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.cfg.Store.ExportJSON())
}

func (s *Server) handleImportBackup(w http.ResponseWriter, r *http.Request) {
	var payload model.StorageJSON
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid backup JSON: "+err.Error())
		return
	}
	replace := r.URL.Query().Get("replace") == "true"
	count, err := s.cfg.Store.ImportJSON(payload, replace)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"imported": count})
}
