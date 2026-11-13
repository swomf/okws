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

		// if bind is "0.0.0.0", its not really useful, we print preferred outbound bind ip instead.
		// its one of my gripes abt python -m http.server since "0.0.0.0" doesnt say how to make another computer reach me
		usefulIPForTerminal, actualPort := SetupIPAndPort(bind, port)
		fmt.Printf("Serving directory browser on http://%s:%d from '%s'\n", usefulIPForTerminal, actualPort, absDir)
		return http.ListenAndServe(fmt.Sprintf("%s:%d", bind, actualPort), nil)
	},
}

// cobra stuff
func init() {
	rootCmd.PersistentFlags().IntVar(&port, "port", 8000, "starting port; try subsequent ports if occupied")
	rootCmd.PersistentFlags().StringVar(&bind, "bind", "0.0.0.0", "bind to this address (default: all interfaces)")
	rootCmd.PersistentFlags().StringVar(&dir, "directory", ".", "serve this directory (default: current directory)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
