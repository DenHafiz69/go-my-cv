package render

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

var (
	reLineBreak    = regexp.MustCompile(`^\\\\\[([^\s\]]+)\]\s*$`)
	reCrossRefDef  = regexp.MustCompile(`^\[~([^\]]+)\]:\s*(.*)$`)
	reCrossRefUse  = regexp.MustCompile(`\[~([^\]]+)\]`)
	reDefListTilde = regexp.MustCompile(`^(\s*)~\s+(.*)$`)
	reDLBlock      = regexp.MustCompile(`(?s)<dl>(.*?)</dl>`)
	reExtLink      = regexp.MustCompile(`<a href="(https?://[^"]+)">`)
	reDisplayMath  = regexp.MustCompile(`(?s)\$\$(.+?)\$\$`)
	reInlineMath   = regexp.MustCompile(`\$([^\s$][^$\n]*?[^\s$]|[^\s$])\$`)
)

func newGoldmark() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.DefinitionList,
		),
		goldmark.WithRendererOptions(
			gmhtml.WithUnsafe(),
		),
	)
}

// RenderHeader renders the YAML frontmatter into the Oh My CV resume-header block.
func RenderHeader(fm FrontMatter) string {
	var b strings.Builder
	b.WriteString(`<div class="resume-header">`)
	if fm.Name != "" {
		b.WriteString("<h1>")
		b.WriteString(fm.Name)
		b.WriteString("</h1>\n")
	}
	for i, item := range fm.Header {
		hasSeparator := i != len(fm.Header)-1 && !fm.Header[i+1].NewLine
		content := strings.TrimSpace(item.Text)
		if item.Link != "" {
			content = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer">%s</a>`, item.Link, content)
		}
		sepClass := ""
		if !hasSeparator {
			sepClass = " no-separator"
		}
		if item.NewLine {
			b.WriteString("<br>\n")
		}
		fmt.Fprintf(&b, "<span class=\"resume-header-item%s\">\n      %s\n    </span>", sepClass, content)
		if i < len(fm.Header)-1 {
			b.WriteString("\n")
		}
	}
	b.WriteString("</div>")
	return b.String()
}

// RenderMarkdown converts Oh My CV markdown (including frontmatter, deflists,
// cross-references, LaTeX commands, and KaTeX math) into inner resume HTML.
func RenderMarkdown(md string) (string, error) {
	fm, body := ParseFrontMatter(md)
	header := RenderHeader(fm)

	// Normalize CRLF to LF.
	body = strings.ReplaceAll(body, "\r\n", "\n")

	// Extract and protect math expressions so Goldmark does not escape backslashes/underscores.
	mathTokens := make(map[string]string)
	mathCounter := 0
	body = reDisplayMath.ReplaceAllStringFunc(body, func(match string) string {
		sub := reDisplayMath.FindStringSubmatch(match)
		key := fmt.Sprintf("GOMYCVMATHBLOCK%dEND", mathCounter)
		mathCounter++
		mathTokens[key] = fmt.Sprintf(`<p class="katex-block-math">$$%s$$</p>`, html.EscapeString(sub[1]))
		return "\n" + key + "\n"
	})
	body = reInlineMath.ReplaceAllStringFunc(body, func(match string) string {
		sub := reInlineMath.FindStringSubmatch(match)
		key := fmt.Sprintf("GOMYCVMATHINLINE%dEND", mathCounter)
		mathCounter++
		mathTokens[key] = fmt.Sprintf(`<span class="katex-inline-math">$%s$</span>`, html.EscapeString(sub[1]))
		return key
	})

	// Preprocess Oh My CV extensions: LaTeX commands, cross-ref definitions, and `~` deflists.
	processed, labelOrder := preprocessExtensions(body)

	// Render with Goldmark.
	var buf bytes.Buffer
	if err := newGoldmark().Convert([]byte(processed), &buf); err != nil {
		return "", err
	}
	rendered := buf.String()

	// Replace inline cross-reference uses [~Label] with superscript links.
	rendered = replaceCrossRefUses(rendered, labelOrder)

	// Split adjacent <dt>/<dd> pairs inside <dl> into separate <dl> elements (matching Oh My CV).
	rendered = resolveDeflists(rendered)

	// Add target="_blank" rel="noopener" to external http(s) links.
	rendered = reExtLink.ReplaceAllString(rendered, `<a href="$1" target="_blank" rel="noopener">`)

	// Restore math placeholders.
	for key, val := range mathTokens {
		rendered = strings.ReplaceAll(rendered, "<p>"+key+"</p>", val)
		rendered = strings.ReplaceAll(rendered, key, val)
	}

	return header + rendered, nil
}

type crossRefState struct {
	labelToID map[string]int
	nextID    int
}

func (c *crossRefState) idFor(label string) int {
	if id, ok := c.labelToID[label]; ok && id > 0 {
		return id
	}
	c.nextID++
	c.labelToID[label] = c.nextID
	return c.nextID
}

func preprocessExtensions(body string) (string, *crossRefState) {
	lines := strings.Split(body, "\n")
	state := &crossRefState{
		labelToID: make(map[string]int),
	}

	// First pass: collect all defined cross-ref labels in order of appearance.
	for _, line := range lines {
		if m := reCrossRefDef.FindStringSubmatch(line); m != nil {
			state.idFor(m[1])
		}
	}

	var out []string
	gm := newGoldmark()
	inCodeFence := false

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inCodeFence = !inCodeFence
			out = append(out, line)
			continue
		}
		if inCodeFence {
			out = append(out, line)
			continue
		}

		// \newpage command
		if trimmed == `\newpage` {
			out = append(out, "", `<div class="md-it-newpage"></div>`, "")
			continue
		}

		// \\[10px] line break command
		if m := reLineBreak.FindStringSubmatch(trimmed); m != nil {
			out = append(out, "", fmt.Sprintf(`<div class="md-it-line-break" style="margin-top:%s;"></div>`, html.EscapeString(m[1])), "")
			continue
		}

		// Cross-reference definition: [~Label]: content (with optional indented continuation lines)
		if m := reCrossRefDef.FindStringSubmatch(line); m != nil {
			label := m[1]
			id := state.idFor(label)
			var blockLines []string
			blockLines = append(blockLines, m[2])

			for i+1 < len(lines) {
				next := lines[i+1]
				if strings.TrimSpace(next) == "" {
					// Peek ahead: if the next non-empty line is indented (4+ spaces or tab), keep it inside the definition.
					j := i + 2
					for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
						j++
					}
					if j < len(lines) && (strings.HasPrefix(lines[j], "    ") || strings.HasPrefix(lines[j], "\t")) {
						blockLines = append(blockLines, "")
						i++
						continue
					}
					break
				}
				if strings.HasPrefix(next, "    ") {
					blockLines = append(blockLines, strings.TrimPrefix(next, "    "))
					i++
					continue
				}
				if strings.HasPrefix(next, "\t") {
					blockLines = append(blockLines, strings.TrimPrefix(next, "\t"))
					i++
					continue
				}
				break
			}

			var defBuf bytes.Buffer
			_ = gm.Convert([]byte(strings.Join(blockLines, "\n")), &defBuf)
			defHTML := fmt.Sprintf(
				`<ul data-scope="cross-ref" data-part="definitions"><li id="cross-ref-%d" data-scope="cross-ref" data-part="definition" data-label="%s">%s</li></ul>`,
				id,
				html.EscapeString(label),
				defBuf.String(),
			)
			out = append(out, "", defHTML, "")
			continue
		}

		// Convert markdown-it-deflist `  ~ Value` syntax to goldmark `:   Value` syntax.
		if m := reDefListTilde.FindStringSubmatch(line); m != nil {
			out = append(out, ":   "+m[2])
			continue
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n"), state
}

func replaceCrossRefUses(rendered string, state *crossRefState) string {
	if len(state.labelToID) == 0 {
		return rendered
	}
	return reCrossRefUse.ReplaceAllStringFunc(rendered, func(match string) string {
		sub := reCrossRefUse.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		label := sub[1]
		id, ok := state.labelToID[label]
		if !ok {
			return match
		}
		anchor := "cross-ref-" + strconv.Itoa(id)
		return fmt.Sprintf(
			`<sup data-scope="cross-ref" data-part="reference"><a data-scope="cross-ref" data-part="link" href="#%s" id="%s">%s</a></sup>`,
			anchor,
			anchor,
			html.EscapeString(label),
		)
	})
}

func resolveDeflists(input string) string {
	return reDLBlock.ReplaceAllStringFunc(input, func(block string) string {
		return strings.ReplaceAll(block, "</dd>\n<dt>", "</dd>\n</dl>\n<dl>\n<dt>")
	})
}
