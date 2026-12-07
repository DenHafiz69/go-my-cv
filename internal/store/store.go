package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/DenHafiz69/go-my-cv/internal/model"
)

var ErrNotFound = errors.New("resume not found")

// Store persists resumes on disk in JSON format.
type Store struct {
	mu       sync.RWMutex
	filePath string
	resumes  map[int64]model.Resume
	nextID   int64
}

// DefaultDataDir returns the XDG data directory for go-my-cv.
func DefaultDataDir() string {
	if dir := os.Getenv("GOMYCV_DATA_DIR"); dir != "" {
		return dir
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "go-my-cv")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".go-my-cv"
	}
	return filepath.Join(home, ".local", "share", "go-my-cv")
}

// Open opens or initializes a file-backed resume store in dataDir.
func Open(dataDir string) (*Store, error) {
	if dataDir == "" {
		dataDir = DefaultDataDir()
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	s := &Store{
		filePath: filepath.Join(dataDir, "resumes.json"),
		resumes:  make(map[int64]model.Resume),
		nextID:   1,
	}

	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read store file: %w", err)
	}
	if len(data) == 0 {
		return nil
	}

	var stored model.StorageJSON
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("parse store file: %w", err)
	}

	for idStr, item := range stored.Data {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			continue
		}
		if id >= s.nextID {
			s.nextID = id + 1
		}
		s.resumes[id] = model.Resume{
			ID:        id,
			Name:      item.Name,
			Markdown:  item.Markdown,
			CSS:       item.CSS,
			Styles:    item.Styles.Normalize(),
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		}
	}
	return nil
}

func (s *Store) saveLocked() error {
	payload := model.StorageJSON{
		Version: model.StorageVersion,
		Data:    make(map[string]model.StorageResume, len(s.resumes)),
	}
	for id, r := range s.resumes {
		payload.Data[strconv.FormatInt(id, 10)] = model.StorageResume{
			Name:      r.Name,
			Markdown:  r.Markdown,
			CSS:       r.CSS,
			Styles:    r.Styles,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal store: %w", err)
	}

	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("write temp store: %w", err)
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		return fmt.Errorf("rename store: %w", err)
	}
	return nil
}

// List returns all resumes sorted by UpdatedAt descending (newest first).
func (s *Store) List() []model.Resume {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]model.Resume, 0, len(s.resumes))
	for _, r := range s.resumes {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].ID > out[j].ID
	})
	return out
}

// Get returns a resume by ID.
func (s *Store) Get(id int64) (model.Resume, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.resumes[id]
	if !ok {
		return model.Resume{}, ErrNotFound
	}
	return r, nil
}

// CreateInput holds fields for creating a new resume.
type CreateInput struct {
	Name     string              `json:"name"`
	Markdown string              `json:"markdown"`
	CSS      string              `json:"css"`
	Styles   *model.ResumeStyles `json:"styles,omitempty"`
}

// Create creates and persists a new resume, filling defaults for omitted fields.
func (s *Store) Create(in CreateInput) (model.Resume, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := strconv.FormatInt(time.Now().UnixMilli(), 10)
	name := in.Name
	if name == "" {
		name = "New Resume"
	}
	md := in.Markdown
	if md == "" {
		md = model.DefaultMarkdown
	}
	css := in.CSS
	if css == "" {
		css = model.DefaultCSS
	}
	styles := model.DefaultStyles()
	if in.Styles != nil {
		styles = in.Styles.Normalize()
	}

	r := model.Resume{
		ID:        s.nextID,
		Name:      name,
		Markdown:  md,
		CSS:       css,
		Styles:    styles,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.nextID++
	s.resumes[r.ID] = r

	if err := s.saveLocked(); err != nil {
		return model.Resume{}, err
	}
	return r, nil
}

// UpdateInput holds optional fields for updating a resume.
type UpdateInput struct {
	Name     *string             `json:"name,omitempty"`
	Markdown *string             `json:"markdown,omitempty"`
	CSS      *string             `json:"css,omitempty"`
	Styles   *model.ResumeStyles `json:"styles,omitempty"`
}

// Update modifies an existing resume by ID.
func (s *Store) Update(id int64, in UpdateInput) (model.Resume, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.resumes[id]
	if !ok {
		return model.Resume{}, ErrNotFound
	}

	if in.Name != nil {
		r.Name = *in.Name
	}
	if in.Markdown != nil {
		r.Markdown = *in.Markdown
	}
	if in.CSS != nil {
		r.CSS = *in.CSS
	}
	if in.Styles != nil {
		r.Styles = in.Styles.Normalize()
	}
	r.UpdatedAt = strconv.FormatInt(time.Now().UnixMilli(), 10)
	s.resumes[id] = r

	if err := s.saveLocked(); err != nil {
		return model.Resume{}, err
	}
	return r, nil
}

// Delete removes a resume by ID.
func (s *Store) Delete(id int64) (model.Resume, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r, ok := s.resumes[id]
	if !ok {
		return model.Resume{}, ErrNotFound
	}
	delete(s.resumes, id)
	if err := s.saveLocked(); err != nil {
		return model.Resume{}, err
	}
	return r, nil
}

// Duplicate clones an existing resume under a new ID.
func (s *Store) Duplicate(id int64) (model.Resume, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	orig, ok := s.resumes[id]
	if !ok {
		return model.Resume{}, ErrNotFound
	}
	now := strconv.FormatInt(time.Now().UnixMilli(), 10)
	dup := orig
	dup.ID = s.nextID
	dup.Name = orig.Name + " Copy"
	dup.CreatedAt = now
	dup.UpdatedAt = now
	s.nextID++
	s.resumes[dup.ID] = dup

	if err := s.saveLocked(); err != nil {
		return model.Resume{}, err
	}
	return dup, nil
}

// ExportJSON returns all resumes in Oh My CV's StorageJSON format.
func (s *Store) ExportJSON() model.StorageJSON {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := model.StorageJSON{
		Version: model.StorageVersion,
		Data:    make(map[string]model.StorageResume, len(s.resumes)),
	}
	for id, r := range s.resumes {
		out.Data[strconv.FormatInt(id, 10)] = model.StorageResume{
			Name:      r.Name,
			Markdown:  r.Markdown,
			CSS:       r.CSS,
			Styles:    r.Styles,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
	}
	return out
}

// ImportJSON imports resumes from Oh My CV's StorageJSON format.
// If replace is true, existing resumes are cleared first.
func (s *Store) ImportJSON(payload model.StorageJSON, replace bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if replace {
		s.resumes = make(map[int64]model.Resume)
		s.nextID = 1
	}

	now := strconv.FormatInt(time.Now().UnixMilli(), 10)
	imported := 0
	for _, item := range payload.Data {
		created := item.CreatedAt
		if created == "" {
			created = now
		}
		updated := item.UpdatedAt
		if updated == "" {
			updated = now
		}
		css := item.CSS
		if css == "" {
			css = model.DefaultCSS
		}
		r := model.Resume{
			ID:        s.nextID,
			Name:      item.Name,
			Markdown:  item.Markdown,
			CSS:       css,
			Styles:    item.Styles.Normalize(),
			CreatedAt: created,
			UpdatedAt: updated,
		}
		s.nextID++
		s.resumes[r.ID] = r
		imported++
	}

	if err := s.saveLocked(); err != nil {
		return 0, err
	}
	return imported, nil
}
