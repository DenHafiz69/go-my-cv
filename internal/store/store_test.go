package store

import (
	"testing"
)

func TestStoreCRUDAndBackup(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	created, err := st.Create(CreateInput{Name: "Software Engineer"})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if created.ID != 1 || created.Name != "Software Engineer" {
		t.Fatalf("unexpected created resume: %+v", created)
	}

	dup, err := st.Duplicate(created.ID)
	if err != nil {
		t.Fatalf("Duplicate error: %v", err)
	}
	if dup.ID != 2 || dup.Name != "Software Engineer Copy" {
		t.Fatalf("unexpected duplicated resume: %+v", dup)
	}

	newName := "Senior SWE"
	updated, err := st.Update(created.ID, UpdateInput{Name: &newName})
	if err != nil || updated.Name != newName {
		t.Fatalf("Update failed: %+v, err=%v", updated, err)
	}

	backup := st.ExportJSON()
	if len(backup.Data) != 2 {
		t.Fatalf("expected 2 resumes in backup, got %d", len(backup.Data))
	}

	// Re-open from disk to verify persistence.
	st2, err := Open(dir)
	if err != nil {
		t.Fatalf("Re-open error: %v", err)
	}
	if len(st2.List()) != 2 {
		t.Fatalf("expected 2 persisted resumes, got %d", len(st2.List()))
	}

	if _, err := st2.Delete(dup.ID); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	if len(st2.List()) != 1 {
		t.Fatalf("expected 1 resume after delete, got %d", len(st2.List()))
	}
}
