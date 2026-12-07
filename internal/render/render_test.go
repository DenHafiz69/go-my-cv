package render

import (
	"strings"
	"testing"

	"github.com/DenHafiz69/go-my-cv/internal/model"
)

func TestRenderDefaultMarkdown(t *testing.T) {
	html, err := RenderMarkdown(model.DefaultMarkdown)
	if err != nil {
		t.Fatalf("RenderMarkdown error: %v", err)
	}

	checks := []string{
		`<div class="resume-header"><h1>Haha Ha</h1>`,
		`<span class="resume-header-item`,
		`<dl>`,
		`<dt><strong>Harvest University</strong></dt>`,
		`<dd>Cambridge, MA</dd>`,
		`data-scope="cross-ref" data-part="definitions"`,
		`data-label="P1"`,
		`data-scope="cross-ref" data-part="reference"`,
		`katex-inline-math`,
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("expected rendered HTML to contain %q", want)
		}
	}
}

func TestLatexCommands(t *testing.T) {
	md := "First page\n\n\\newpage\n\n\\\\[12px]\n\nSecond page"
	html, err := RenderMarkdown(md)
	if err != nil {
		t.Fatalf("RenderMarkdown error: %v", err)
	}
	if !strings.Contains(html, `<div class="md-it-newpage"></div>`) {
		t.Errorf("missing newpage div: %s", html)
	}
	if !strings.Contains(html, `<div class="md-it-line-break" style="margin-top:12px;"></div>`) {
		t.Errorf("missing line-break div: %s", html)
	}
}

func TestRenderHTMLStandalone(t *testing.T) {
	doc, err := RenderHTML(HTMLOptions{
		Title:    "Test CV",
		Markdown: model.DefaultMarkdown,
		Styles:   model.DefaultStyles(),
	})
	if err != nil {
		t.Fatalf("RenderHTML error: %v", err)
	}
	if !strings.Contains(doc, "<title>Test CV</title>") {
		t.Errorf("missing title in standalone HTML")
	}
	if !strings.Contains(doc, "@page { size: A4; margin: 0; }") {
		t.Errorf("missing print page size rule")
	}
	if !strings.Contains(doc, "iconify.min.js") {
		t.Errorf("expected iconify script when icons are used")
	}
	if !strings.Contains(doc, "katex.min.js") {
		t.Errorf("expected katex script when math is used")
	}
	if !strings.Contains(doc, `copy.style.position = "absolute"`) {
		t.Errorf("expected off-flow absolute positioning for pagination measurement")
	}
}
