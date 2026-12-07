package model

import "strings"

// Font represents a font choice for EN or CJK text.
type Font struct {
	Name       string `json:"name" yaml:"name"`
	FontFamily string `json:"fontFamily,omitempty" yaml:"fontFamily,omitempty"`
}

// EffectiveFamily returns the CSS font-family name.
func (f Font) EffectiveFamily() string {
	if strings.TrimSpace(f.FontFamily) != "" {
		return f.FontFamily
	}
	return f.Name
}

// PaperDimensions holds paper dimensions in millimeters.
type PaperDimensions struct {
	WidthMM  float64
	HeightMM float64
}

// PaperSizes mirrors site/src/composables/constant/variables/papers.ts.
var PaperSizes = map[string]PaperDimensions{
	"A4": {
		WidthMM:  210,
		HeightMM: 299, // 297 + 2
	},
	"letter": {
		WidthMM:  215.9,
		HeightMM: 282.4, // 279.4 + 3
	},
}

const (
	MMToPx          = 3.78
	PrintBottomPx   = 10
	PreviewID       = "preview"
	PreviewSelector = "#resume-preview"
	StorageVersion  = "v1"
)

// ResumeStyles holds all visual styling options for a resume.
type ResumeStyles struct {
	MarginV        int     `json:"marginV" yaml:"marginV"`
	MarginH        int     `json:"marginH" yaml:"marginH"`
	LineHeight     float64 `json:"lineHeight" yaml:"lineHeight"`
	ParagraphSpace int     `json:"paragraphSpace" yaml:"paragraphSpace"`
	ThemeColor     string  `json:"themeColor" yaml:"themeColor"`
	FontCJK        Font    `json:"fontCJK" yaml:"fontCJK"`
	FontEN         Font    `json:"fontEN" yaml:"fontEN"`
	FontSize       int     `json:"fontSize" yaml:"fontSize"`
	Paper          string  `json:"paper" yaml:"paper"`
}

// Normalize fills in default values for any unset style fields.
func (s ResumeStyles) Normalize() ResumeStyles {
	def := DefaultStyles()
	if s.MarginV <= 0 {
		s.MarginV = def.MarginV
	}
	if s.MarginH <= 0 {
		s.MarginH = def.MarginH
	}
	if s.LineHeight <= 0 {
		s.LineHeight = def.LineHeight
	}
	if s.ParagraphSpace < 0 {
		s.ParagraphSpace = def.ParagraphSpace
	}
	if strings.TrimSpace(s.ThemeColor) == "" {
		s.ThemeColor = def.ThemeColor
	}
	if strings.TrimSpace(s.FontEN.Name) == "" && strings.TrimSpace(s.FontEN.FontFamily) == "" {
		s.FontEN = def.FontEN
	}
	if strings.TrimSpace(s.FontCJK.Name) == "" && strings.TrimSpace(s.FontCJK.FontFamily) == "" {
		s.FontCJK = def.FontCJK
	}
	if s.FontSize <= 0 {
		s.FontSize = def.FontSize
	}
	switch strings.ToLower(strings.TrimSpace(s.Paper)) {
	case "letter", "us-letter", "us letter":
		s.Paper = "letter"
	default:
		s.Paper = "A4"
	}
	return s
}

// Resume matches Oh My CV's DbResume structure.
type Resume struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	Markdown  string       `json:"markdown"`
	CSS       string       `json:"css"`
	Styles    ResumeStyles `json:"styles"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}

// StorageResume omits ID for Oh My CV's StorageJson map format.
type StorageResume struct {
	Name      string       `json:"name"`
	Markdown  string       `json:"markdown"`
	CSS       string       `json:"css"`
	Styles    ResumeStyles `json:"styles"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}

// StorageJSON is 100% compatible with Oh My CV's exported JSON backup format.
type StorageJSON struct {
	Version string                   `json:"version"`
	Data    map[string]StorageResume `json:"data"`
}
