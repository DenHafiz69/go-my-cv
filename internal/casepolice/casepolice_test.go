package casepolice

import "testing"

func TestReplace(t *testing.T) {
	input := "Built with Javascript, Typescript, and hosted on Github using Postgresql."
	res := Replace(input, Options{})
	want := "Built with JavaScript, TypeScript, and hosted on GitHub using PostgreSQL."
	if res.Code != want {
		t.Fatalf("got %q, want %q", res.Code, want)
	}
	if len(res.Changed) != 4 {
		t.Fatalf("expected 4 changes, got %d", len(res.Changed))
	}
}

func TestDisableAndIgnore(t *testing.T) {
	disabled := "<!-- @case-police-disable -->\nGithub and Javascript"
	res := Replace(disabled, Options{})
	if res.Code != disabled || len(res.Changed) != 0 {
		t.Fatalf("expected no changes when disabled, got %+v", res)
	}

	ignored := "<!-- @case-police-ignore github -->\nGithub and Javascript"
	res = Replace(ignored, Options{})
	want := "<!-- @case-police-ignore github -->\nGithub and JavaScript"
	if res.Code != want {
		t.Fatalf("got %q, want %q", res.Code, want)
	}
}

func TestAllLowercaseUntouched(t *testing.T) {
	input := "https://github.com/DenHafiz69/go-my-cv"
	res := Replace(input, Options{})
	if res.Code != input || len(res.Changed) != 0 {
		t.Fatalf("lowercase URL should not be modified, got %q", res.Code)
	}
}
