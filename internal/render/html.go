package render

import (
	"fmt"
	"html"
	"math"
	"net/url"
	"strings"

	"github.com/DenHafiz69/go-my-cv/internal/model"
)

// HTMLOptions configures standalone HTML generation.
type HTMLOptions struct {
	Title     string
	Markdown  string
	CSS       string
	Styles    model.ResumeStyles
	FontsBase string // Optional base URL (e.g. "/fonts") for local bundled fonts
}

// DynamicToolbarCSS builds the dynamic CSS equivalent to site/src/utils/css.ts.
func DynamicToolbarCSS(styles model.ResumeStyles) string {
	styles = styles.Normalize()
	sel := model.PreviewSelector
	fontEN := styles.FontEN.EffectiveFamily()
	fontCJK := styles.FontCJK.EffectiveFamily()

	var b strings.Builder
	fmt.Fprintf(&b, `%s { font-family: "%s", "%s", Arial, Helvetica, sans-serif; }`, sel, fontEN, fontCJK)
	fmt.Fprintf(&b, "\n%s { font-size: %dpx; }", sel, styles.FontSize)
	fmt.Fprintf(&b, "\n%s :not(.resume-header-item) > a { color: %s; }", sel, styles.ThemeColor)
	fmt.Fprintf(&b, "\n%s h1, %s h2, %s h3 { color: %s; }", sel, sel, sel, styles.ThemeColor)
	fmt.Fprintf(&b, "\n%s h2 { border-bottom-color: %s; }", sel, styles.ThemeColor)
	fmt.Fprintf(&b, "\n%s h2 { margin-top: %dpx; }", sel, styles.ParagraphSpace)
	fmt.Fprintf(&b, "\n%s p, %s li { line-height: %.2f; }", sel, sel, styles.LineHeight)
	fmt.Fprintf(&b, "\n%s h2, %s h3 { line-height: %.2f; }", sel, sel, styles.LineHeight*1.154)
	fmt.Fprintf(&b, "\n%s dl { line-height: %.2f; }", sel, styles.LineHeight*1.038)
	fmt.Fprintf(&b, "\n@media print { @page { size: %s; margin: 0; } }", styles.Paper)
	return b.String()
}

var systemFonts = map[string]bool{
	"arial": true, "arial black": true, "arial narrow": true,
	"courier new": true, "georgia": true, "palatino": true,
	"tahoma": true, "times new roman": true, "trebuchet ms": true,
	"verdana": true, "minion pro": true, "adobe garamond pro": true,
	"cmu sans serif": true, "euclid": true, "tex gyre pagella": true,
	"times newer roman": true, "hkst": true, "lxgw wenkai": true,
}

func googleFontLinks(styles model.ResumeStyles) string {
	var links strings.Builder
	for _, f := range []model.Font{styles.FontEN, styles.FontCJK} {
		fam := strings.TrimSpace(f.EffectiveFamily())
		if fam == "" || systemFonts[strings.ToLower(fam)] {
			continue
		}
		q := url.QueryEscape(fam)
		fmt.Fprintf(&links, `<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=%s:ital,wght@0,400;0,700;1,400;1,700&display=swap">`+"\n", q)
	}
	return links.String()
}

func localFontsCSS(baseURL string) string {
	if baseURL == "" {
		return ""
	}
	base := strings.TrimRight(baseURL, "/")
	return fmt.Sprintf(`
@font-face { font-family: "Minion Pro"; font-style: normal; font-weight: normal; src: url("%s/minion-pro/regular.otf") format("opentype"); }
@font-face { font-family: "Minion Pro"; font-style: normal; font-weight: bold; src: url("%s/minion-pro/bold.otf") format("opentype"); }
@font-face { font-family: "Minion Pro"; font-style: italic; font-weight: normal; src: url("%s/minion-pro/italic.otf") format("opentype"); }
@font-face { font-family: "Minion Pro"; font-style: italic; font-weight: bold; src: url("%s/minion-pro/bolditalic.otf") format("opentype"); }
@font-face { font-family: "CMU Sans Serif"; font-style: normal; font-weight: normal; src: url("%s/cmu-sans-serif/regular.ttf") format("truetype"); }
@font-face { font-family: "CMU Sans Serif"; font-style: normal; font-weight: bold; src: url("%s/cmu-sans-serif/bold.ttf") format("truetype"); }
@font-face { font-family: "Times Newer Roman"; font-style: normal; font-weight: normal; src: url("%s/times-newer-roman/regular.otf") format("opentype"); }
@font-face { font-family: "Times Newer Roman"; font-style: normal; font-weight: bold; src: url("%s/times-newer-roman/bold.otf") format("opentype"); }
@font-face { font-family: "Tex Gyre Pagella"; font-style: normal; font-weight: normal; src: url("%s/tex-gyre-pagella/regular.otf") format("opentype"); }
@font-face { font-family: "Tex Gyre Pagella"; font-style: normal; font-weight: bold; src: url("%s/tex-gyre-pagella/bold.otf") format("opentype"); }
@font-face { font-family: "Adobe Garamond Pro"; font-style: normal; font-weight: normal; src: url("%s/adobe-garamond-pro/regular.ttf") format("truetype"); }
@font-face { font-family: "Adobe Garamond Pro"; font-style: normal; font-weight: bold; src: url("%s/adobe-garamond-pro/bold.ttf") format("truetype"); }
@font-face { font-family: "Euclid"; font-style: normal; font-weight: normal; src: url("%s/euclid/regular.ttf") format("truetype"); }
@font-face { font-family: "Euclid"; font-style: normal; font-weight: bold; src: url("%s/euclid/bold.ttf") format("truetype"); }
@font-face { font-family: "HKST"; font-style: normal; font-weight: normal; src: url("%s/hkst/w7.ttf") format("truetype"); }
@font-face { font-family: "HKST"; font-style: normal; font-weight: bold; src: url("%s/hkst/w9.ttf") format("truetype"); }
@font-face { font-family: "LXGW WenKai"; font-style: normal; font-weight: normal; src: url("%s/lxgw-wen-kai/regular.ttf") format("truetype"); }
@font-face { font-family: "LXGW WenKai"; font-style: normal; font-weight: bold; src: url("%s/lxgw-wen-kai/bold.ttf") format("truetype"); }
`, base, base, base, base, base, base, base, base, base, base, base, base, base, base, base, base, base, base)
}

// RenderHTML renders a complete, print-ready standalone HTML document for the resume.
func RenderHTML(opts HTMLOptions) (string, error) {
	styles := opts.Styles.Normalize()
	customCSS := opts.CSS
	if strings.TrimSpace(customCSS) == "" {
		customCSS = model.DefaultCSS
	}
	title := opts.Title
	if title == "" {
		title = "Resume"
	}

	innerHTML, err := RenderMarkdown(opts.Markdown)
	if err != nil {
		return "", err
	}

	paper, ok := model.PaperSizes[styles.Paper]
	if !ok {
		paper = model.PaperSizes["A4"]
	}
	// Match Chromium's 96 DPI CSS pixel height for @page (100vh in print).
	physicalHeightMM := paper.HeightMM
	if styles.Paper == "A4" {
		physicalHeightMM = 297.0
	} else if styles.Paper == "letter" {
		physicalHeightMM = 279.4
	}
	pageHeightPx := int(math.Floor(physicalHeightMM * 96.0 / 25.4))
	marginBottom := styles.MarginV - 10
	if marginBottom < model.PrintBottomPx {
		marginBottom = model.PrintBottomPx
	}

	hasMath := strings.Contains(innerHTML, "katex-inline-math") || strings.Contains(innerHTML, "katex-block-math")
	hasIcons := strings.Contains(innerHTML, "iconify")

	var headExtras strings.Builder
	headExtras.WriteString(googleFontLinks(styles))
	if hasMath {
		headExtras.WriteString(`<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/katex.min.css">` + "\n")
		headExtras.WriteString(`<script defer src="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/katex.min.js"></script>` + "\n")
		headExtras.WriteString(`<script defer src="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/contrib/auto-render.min.js"></script>` + "\n")
	}
	if hasIcons {
		headExtras.WriteString(`<script defer src="https://code.iconify.design/3/3.1.1/iconify.min.js"></script>` + "\n")
	}

	doc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
%s<style>
%s
*, *::before, *::after { box-sizing: border-box; }
html, body { margin: 0; padding: 0; background: #e5e7eb; }
body { display: flex; justify-content: center; padding: 20px 0; }
#resume-preview { display: flex; flex-direction: column; gap: 12px; }
#resume-preview [data-scope="vue-smart-pages"][data-part="page"] {
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.12);
  overflow: hidden;
}
svg.iconify { display: inline-block; }
%s
%s
@media print {
  html, body { background: white !important; padding: 0 !important; display: block !important; }
  #resume-preview {
    print-color-adjust: exact;
    -webkit-print-color-adjust: exact;
    gap: 0 !important;
  }
  #resume-preview [data-scope="vue-smart-pages"][data-part="page"] {
    box-shadow: none !important;
    break-before: page;
    page-break-before: always;
    height: 100vh !important;
  }
  #resume-preview [data-scope="vue-smart-pages"][data-part="page"]:first-child {
    break-before: auto;
    page-break-before: auto;
  }
}
</style>
</head>
<body>
<div class="resume-render" id="resume-preview">%s</div>
<script>
(function() {
  var PAGE_WIDTH_MM = %.2f;
  var PAGE_HEIGHT_PX = %d;
  var MARGINS = { top: %d, right: %d, bottom: %d, left: %d };

  function elementHeight(el) {
    var st = window.getComputedStyle(el);
    var mt = parseInt(st.marginTop, 10) || 0;
    var mb = parseInt(st.marginBottom, 10) || 0;
    return el.clientHeight + mt + mb;
  }

  function setWidthAndMargins(el) {
    el.style.width = PAGE_WIDTH_MM + "mm";
    el.style.padding = MARGINS.top + "px " + MARGINS.right + "px " + MARGINS.bottom + "px " + MARGINS.left + "px";
  }

  function createPage() {
    var page = document.createElement("div");
    page.dataset.scope = "vue-smart-pages";
    page.dataset.part = "page";
    page.style.height = PAGE_HEIGHT_PX + "px";
    setWidthAndMargins(page);
    return page;
  }

  function paginate() {
    var target = document.getElementById("resume-preview");
    if (!target || target.dataset.paginated === "true") return;

    var copy = target.cloneNode(true);
    copy.style.position = "absolute";
    copy.style.left = "-99999px";
    copy.style.top = "0";
    copy.style.visibility = "hidden";
    copy.style.flexShrink = "0";
    setWidthAndMargins(copy);
    document.body.appendChild(copy);

    var maxHeight = PAGE_HEIGHT_PX - MARGINS.top - MARGINS.bottom;
    var pages = document.createElement("div");
    var accHeight = 0;
    var page = createPage();

    var children = Array.from(copy.children);
    children.forEach(function(child, idx) {
      if (child.className === "md-it-newpage") {
        if (accHeight > 0) {
          pages.appendChild(page);
          accHeight = 0;
          page = createPage();
        }
        return;
      }

      var childHeight = elementHeight(child);
      var isHeading = /^H[1-3]$/.test(child.tagName);
      var nextHeight = (isHeading && idx + 1 < children.length) ? elementHeight(children[idx + 1]) : 0;

      if (accHeight > 0 && (accHeight + childHeight + nextHeight > maxHeight)) {
        pages.appendChild(page);
        accHeight = 0;
        page = createPage();
      }

      page.appendChild(child);
      accHeight += childHeight;
    });

    pages.appendChild(page);
    target.innerHTML = pages.innerHTML;
    target.dataset.paginated = "true";
    document.body.removeChild(copy);
  }

  function run() {
    if (typeof renderMathInElement === "function") {
      renderMathInElement(document.getElementById("resume-preview"), {
        delimiters: [
          { left: "$$", right: "$$", display: true },
          { left: "$", right: "$", display: false }
        ],
        throwOnError: false
      });
    }
    var ready = (document.fonts && document.fonts.ready) ? document.fonts.ready : Promise.resolve();
    ready.then(function() {
      setTimeout(paginate, 100);
    });
  }

  if (document.readyState === "complete") {
    run();
  } else {
    window.addEventListener("load", run);
  }
})();
</script>
</body>
</html>
`,
		html.EscapeString(title),
		headExtras.String(),
		localFontsCSS(opts.FontsBase),
		customCSS,
		DynamicToolbarCSS(styles),
		innerHTML,
		paper.WidthMM,
		pageHeightPx,
		styles.MarginV,
		styles.MarginH,
		marginBottom,
		styles.MarginH,
	)

	return doc, nil
}
