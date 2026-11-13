package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	port int
	bind string
	dir  string
)

var rootCmd = &cobra.Command{
	Use:   "okws",
	Short: "A simple HTTP server",
	Long:  "A simple HTTP server that serves files from a specified directory.",
	RunE: func(cmd *cobra.Command, args []string) error {
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return fmt.Errorf("error getting directory: %w", err)
		}

		if err := os.Chdir(absDir); err != nil {
			return fmt.Errorf("could not chdir: %w", err)
		}

		http.HandleFunc("/", directoryHandler(absDir))

		// if bind isnt given, we serve default 0.0.0.0 but print preferred outbound bind ip as if we are serving there.
		// it's kinda cosmetic but it's to be convenient with saying outbound IP, while also flexible with loopback and stuff
		// its one of my gripes abt python -m http.server since "0.0.0.0" doesnt say how to make another computer reach me
		address, bindToDisplayOnTerminal := setupAddress(bind, port)
		fmt.Printf("Serving directory browser on http://%s:%d from '%s'\n", bindToDisplayOnTerminal, port, absDir)
		return http.ListenAndServe(address, nil)
	},
}

// cobra stuff
func init() {
	rootCmd.PersistentFlags().IntVar(&port, "port", 8000, "bind to this port (default: 8000)")
	rootCmd.PersistentFlags().StringVar(&bind, "bind", "", "bind to this address (default: all interfaces)")
	rootCmd.PersistentFlags().StringVar(&dir, "directory", ".", "serve this directory (default: current directory)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
