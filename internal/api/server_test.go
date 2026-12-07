package api

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DenHafiz69/go-my-cv/internal/store"
)

func TestAPIAndClientEndToEnd(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}

	srv := NewServer(ServerConfig{
		Store:   st,
		Version: "test",
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	client := NewClient(ts.URL)

	// Create
	r, err := client.CreateResume(store.CreateInput{Name: "API Resume"})
	if err != nil {
		t.Fatalf("CreateResume: %v", err)
	}
	if r.ID != 1 || r.Name != "API Resume" {
		t.Fatalf("unexpected resume: %+v", r)
	}

	// List
	list, err := client.ListResumes()
	if err != nil || len(list) != 1 {
		t.Fatalf("ListResumes: len=%d err=%v", len(list), err)
	}

	// Render HTML via API
	htmlBytes, err := client.ResumeHTML(r.ID)
	if err != nil {
		t.Fatalf("ResumeHTML: %v", err)
	}
	if !strings.Contains(string(htmlBytes), "Haha Ha") {
		t.Fatalf("expected default resume content in rendered HTML")
	}

	// Case police via API
	cp, err := client.CasePolice(CasePoliceRequest{Code: "Github and Typescript"})
	if err != nil {
		t.Fatalf("CasePolice: %v", err)
	}
	if cp.Code != "GitHub and TypeScript" {
		t.Fatalf("unexpected case-police result: %q", cp.Code)
	}

	// Delete
	if _, err := client.DeleteResume(r.ID); err != nil {
		t.Fatalf("DeleteResume: %v", err)
	}
}
