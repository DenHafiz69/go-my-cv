package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DenHafiz69/go-my-cv/internal/casepolice"
	"github.com/DenHafiz69/go-my-cv/internal/model"
	"github.com/DenHafiz69/go-my-cv/internal/store"
)

// Client talks to a running go-my-cv Go API server.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient creates a new API client for baseURL (e.g. "http://127.0.0.1:8080").
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (c *Client) doJSON(method, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var errBody map[string]string
		if json.Unmarshal(respBytes, &errBody) == nil && errBody["error"] != "" {
			return fmt.Errorf("api %s %s (%d): %s", method, path, resp.StatusCode, errBody["error"])
		}
		return fmt.Errorf("api %s %s (%d): %s", method, path, resp.StatusCode, string(respBytes))
	}
	if out != nil && len(respBytes) > 0 {
		return json.Unmarshal(respBytes, out)
	}
	return nil
}

func (c *Client) doRaw(method, path string, in any) ([]byte, error) {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("api %s %s (%d): %s", method, path, resp.StatusCode, string(respBytes))
	}
	return respBytes, nil
}

func (c *Client) ListResumes() ([]model.Resume, error) {
	var out []model.Resume
	err := c.doJSON(http.MethodGet, "/api/resumes", nil, &out)
	return out, err
}

func (c *Client) CreateResume(in store.CreateInput) (model.Resume, error) {
	var out model.Resume
	err := c.doJSON(http.MethodPost, "/api/resumes", in, &out)
	return out, err
}

func (c *Client) GetResume(id int64) (model.Resume, error) {
	var out model.Resume
	err := c.doJSON(http.MethodGet, fmt.Sprintf("/api/resumes/%d", id), nil, &out)
	return out, err
}

func (c *Client) UpdateResume(id int64, in store.UpdateInput) (model.Resume, error) {
	var out model.Resume
	err := c.doJSON(http.MethodPut, fmt.Sprintf("/api/resumes/%d", id), in, &out)
	return out, err
}

func (c *Client) DeleteResume(id int64) (model.Resume, error) {
	var out model.Resume
	err := c.doJSON(http.MethodDelete, fmt.Sprintf("/api/resumes/%d", id), nil, &out)
	return out, err
}

func (c *Client) DuplicateResume(id int64) (model.Resume, error) {
	var out model.Resume
	err := c.doJSON(http.MethodPost, fmt.Sprintf("/api/resumes/%d/duplicate", id), nil, &out)
	return out, err
}

func (c *Client) RenderHTML(req RenderRequest) ([]byte, error) {
	return c.doRaw(http.MethodPost, "/api/render/html", req)
}

func (c *Client) RenderPDF(req RenderRequest) ([]byte, error) {
	return c.doRaw(http.MethodPost, "/api/render/pdf", req)
}

func (c *Client) ResumeHTML(id int64) ([]byte, error) {
	return c.doRaw(http.MethodGet, fmt.Sprintf("/api/resumes/%d/html", id), nil)
}

func (c *Client) ResumePDF(id int64) ([]byte, error) {
	return c.doRaw(http.MethodGet, fmt.Sprintf("/api/resumes/%d/pdf", id), nil)
}

func (c *Client) CasePolice(req CasePoliceRequest) (casepolice.Result, error) {
	var out casepolice.Result
	err := c.doJSON(http.MethodPost, "/api/case-police", req, &out)
	return out, err
}

func (c *Client) ExportBackup() (model.StorageJSON, error) {
	var out model.StorageJSON
	err := c.doJSON(http.MethodGet, "/api/backup", nil, &out)
	return out, err
}

func (c *Client) ImportBackup(payload model.StorageJSON, replace bool) (int, error) {
	path := "/api/backup"
	if replace {
		path += "?replace=true"
	}
	var resp struct {
		Imported int `json:"imported"`
	}
	err := c.doJSON(http.MethodPost, path, payload, &resp)
	return resp.Imported, err
}
