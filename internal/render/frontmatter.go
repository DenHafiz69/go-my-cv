package render

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// HeaderItem represents a single entry in the resume YAML frontmatter header.
type HeaderItem struct {
	Text    string `yaml:"text" json:"text"`
	Link    string `yaml:"link,omitempty" json:"link,omitempty"`
	NewLine bool   `yaml:"newLine,omitempty" json:"newLine,omitempty"`
}

// FrontMatter represents the YAML frontmatter of an Oh My CV resume.
type FrontMatter struct {
	Name   string       `yaml:"name,omitempty" json:"name,omitempty"`
	Header []HeaderItem `yaml:"header,omitempty" json:"header,omitempty"`
}

// ParseFrontMatter extracts optional YAML frontmatter delimited by `---` or `= yaml =`.
func ParseFrontMatter(content string) (FrontMatter, string) {
	// Strip UTF-8 BOM if present.
	content = strings.TrimPrefix(content, "\ufeff")

	lines := strings.Split(content, "\n")
	if len(lines) == 0 {
		return FrontMatter{}, content
	}

	first := strings.TrimSpace(strings.TrimSuffix(lines[0], "\r"))
	if first != "---" && first != "= yaml =" {
		return FrontMatter{}, content
	}

	endIdx := -1
	for i := 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(strings.TrimSuffix(lines[i], "\r"))
		if trimmed == first || trimmed == "..." {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return FrontMatter{}, content
	}

	yamlStr := strings.Join(lines[1:endIdx], "\n")
	body := strings.Join(lines[endIdx+1:], "\n")

	var fm FrontMatter
	if err := yaml.Unmarshal([]byte(yamlStr), &fm); err != nil {
		return FrontMatter{}, body
	}
	return fm, body
}
