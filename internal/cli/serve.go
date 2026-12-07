package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/DenHafiz69/go-my-cv/internal/api"
)

func newServeCmd() *cobra.Command {
	var (
		host   string
		port   int
		webDir string
		open   bool
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the Go REST API server (and optional Oh My CV web UI)",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := openLocalStore()
			if err != nil {
				return err
			}

			if webDir == "" {
				defaultWeb := filepath.Join("site", ".output", "public")
				if info, statErr := os.Stat(defaultWeb); statErr == nil && info.IsDir() {
					webDir = defaultWeb
				}
			}

			srv := api.NewServer(api.ServerConfig{
				Store:    st,
				WebDir:   webDir,
				FontsDir: resolveFontsDir(),
				Version:  versionStr,
			})

			addr := fmt.Sprintf("%s:%d", host, port)
			httpSrv := &http.Server{
				Addr:              addr,
				Handler:           srv.Handler(),
				ReadHeaderTimeout: 10 * time.Second,
			}

			url := fmt.Sprintf("http://%s", addr)
			fmt.Printf("go-my-cv API server listening on %s\n", url)
			if webDir != "" {
				fmt.Printf("Serving web UI from %s\n", webDir)
			}
			fmt.Println("Press Ctrl+C to stop.")

			if open {
				go openBrowser(url)
			}

			errCh := make(chan error, 1)
			go func() {
				if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					errCh <- err
				}
				close(errCh)
			}()

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

			select {
			case err := <-errCh:
				return err
			case <-sigCh:
				fmt.Println("\nShutting down...")
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				return httpSrv.Shutdown(ctx)
			}
		},
	}

	cmd.Flags().StringVar(&host, "host", "127.0.0.1", "Bind host")
	cmd.Flags().IntVarP(&port, "port", "p", 8080, "Bind port")
	cmd.Flags().StringVar(&webDir, "web-dir", "", "Path to built Oh My CV static web directory (default: site/.output/public if present)")
	cmd.Flags().BoolVar(&open, "open", false, "Open server URL in default browser")

	return cmd
}

func openBrowser(url string) {
	time.Sleep(300 * time.Millisecond)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
