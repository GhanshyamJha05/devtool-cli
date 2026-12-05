package cmd

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/GhanshyamJha05/devtool-cli/internal/utils"

	"github.com/spf13/cobra"
)

var (
	port     string
	bindAddr string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start a local HTTP server",
	Long: `Start a simple local HTTP server to serve static files from the current directory.
By default, it binds to 127.0.0.1 (localhost only). Use --bind 0.0.0.0 to expose on all interfaces.

Example:
  devtool serve
  devtool serve --port 8080
  devtool serve --bind 0.0.0.0 --port 8080`,
	RunE: func(cmd *cobra.Command, args []string) error {
		addr := net.JoinHostPort(bindAddr, port)
		if bindAddr == "0.0.0.0" || bindAddr == "::" || bindAddr == "" {
			utils.PrintWarning("Binding to all network interfaces — files in the current directory are accessible over the network!")
		}

		displayHost := bindAddr
		if displayHost == "" {
			displayHost = "0.0.0.0"
		}
		utils.PrintSuccess(fmt.Sprintf("Serving HTTP on %s port %s (http://%s/)", displayHost, port, net.JoinHostPort(displayHost, port)))

		srv := &http.Server{
			Addr:              addr,
			Handler:           http.FileServer(http.Dir(".")),
			ReadHeaderTimeout: 10 * time.Second,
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
