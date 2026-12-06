package cmd

import (
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/GhanshyamJha05/devtool-cli/internal/utils"

	"github.com/spf13/cobra"
)

var (
	port     string
	bindAddr string
)

// safeRootMiddleware wraps http.FileServer so that any request path containing
// ".." segments (or otherwise escaping the configured root) is rejected with a
// 403 instead of serving files outside the working directory.
func safeRootMiddleware(root string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := filepath.Clean(r.URL.Path)
		if strings.Contains(cleanPath, "..") {
			utils.PrintWarning(fmt.Sprintf("Blocked path traversal attempt: %s", r.URL.Path))
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start a local HTTP server",
	Long: `Start a simple local HTTP server to serve static files from the current directory.
By default, it binds to 127.0.0.1 (localhost only). Use --bind 0.0.0.0 to expose on all interfaces.

Security:
  - Path traversal segments ("..") in the request path are rejected with 403.
  - Only ReadHeaderTimeout, WriteTimeout, and IdleTimeout are enforced so slow
    clients cannot hold connections open indefinitely.

Example:
  devtool serve
  devtool serve --port 8080
  devtool serve --bind 0.0.0.0 --port 8080`,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := filepath.Abs(".")
		if err != nil {
			utils.PrintError(fmt.Sprintf("Failed to resolve current directory: %v", err))
			return fmt.Errorf("failed to resolve current directory: %w", err)
		}

		addr := net.JoinHostPort(bindAddr, port)
		if bindAddr == "0.0.0.0" || bindAddr == "::" || bindAddr == "" {
			utils.PrintWarning("Binding to all network interfaces — files in the current directory are accessible over the network!")
		}

		displayHost := bindAddr
		if displayHost == "" {
			displayHost = "0.0.0.0"
		}
		utils.PrintSuccess(fmt.Sprintf("Serving HTTP on %s port %s (http://%s/)", displayHost, port, net.JoinHostPort(displayHost, port)))
		utils.PrintInfo(fmt.Sprintf("Root directory: %s", root))

		fileServer := http.FileServer(http.Dir(root))
		handler := safeRootMiddleware(root, fileServer)

		srv := &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       120 * time.Second,
		}

		if err := srv.ListenAndServe(); err != nil {
			utils.PrintError(fmt.Sprintf("Server failed: %v", err))
			return fmt.Errorf("server failed: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().StringVarP(&port, "port", "p", "8080", "port to listen on")
	serveCmd.Flags().StringVarP(&bindAddr, "bind", "b", "127.0.0.1", "address to bind to (use 0.0.0.0 to listen on all interfaces)")
}
