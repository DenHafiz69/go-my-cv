package render

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// FindChromium locates a Chromium-based browser binary for headless PDF printing.
func FindChromium() (string, error) {
	if envBin := os.Getenv("GOMYCV_CHROME_BIN"); envBin != "" {
		if path, err := exec.LookPath(envBin); err == nil {
			return path, nil
		}
	}
	candidates := []string{
		"chromium",
		"chromium-browser",
		"google-chrome",
		"google-chrome-stable",
		"brave-browser",
		"microsoft-edge",
		"microsoft-edge-stable",
	}
	for _, name := range candidates {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", errors.New("no Chromium-based browser found in PATH (install chromium or google-chrome, or set GOMYCV_CHROME_BIN)")
}

// ExportPDF renders HTMLOptions to a PDF byte slice using headless Chromium.
// If fontsDir is non-empty and exists on disk, local fonts are served at /fonts/.
func ExportPDF(ctx context.Context, opts HTMLOptions, fontsDir string) ([]byte, error) {
	chromeBin, err := FindChromium()
	if err != nil {
		return nil, err
	}

	if fontsDir != "" {
		if info, statErr := os.Stat(fontsDir); statErr == nil && info.IsDir() {
			opts.FontsBase = "/fonts"
		} else {
			fontsDir = ""
		}
	}

	htmlDoc, err := RenderHTML(opts)
	if err != nil {
		return nil, fmt.Errorf("render html: %w", err)
	}

	// Serve the HTML and optional fonts over an ephemeral local HTTP server so
	// fonts, Iconify, and KaTeX render identically to the browser.
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(htmlDoc))
	})
	if fontsDir != "" {
		mux.Handle("/fonts/", http.StripPrefix("/fonts/", http.FileServer(http.Dir(fontsDir))))
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen ephemeral port: %w", err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	tmpDir, err := os.MkdirTemp("", "go-my-cv-pdf-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	outPath := filepath.Join(tmpDir, "resume.pdf")
	targetURL := fmt.Sprintf("http://%s/", ln.Addr().String())

	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	args := []string{
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--disable-software-rasterizer",
		"--no-pdf-header-footer",
		"--print-to-pdf-no-header",
		"--virtual-time-budget=4000",
		"--print-to-pdf=" + outPath,
		targetURL,
	}

	cmd := exec.CommandContext(runCtx, chromeBin, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback for older Chromium versions that don't support --headless=new.
		args[0] = "--headless"
		cmd2 := exec.CommandContext(runCtx, chromeBin, args...)
		output2, err2 := cmd2.CombinedOutput()
		if err2 != nil {
			return nil, fmt.Errorf("chromium pdf export failed: %w\n%s\n%s", err2, string(output), string(output2))
		}
	}

	pdfBytes, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("read generated pdf: %w", err)
	}
	return pdfBytes, nil
}
