package main

import (
	"fmt"
	"log"
	"os"

	"github.com/lazyapi/lazyapi/pkg/app"
	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	buildDate = ""
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "lazyapi",
		Short: "A terminal UI for API testing",
		Long:  `LazyAPI is a terminal UI for testing APIs, similar to Postman but in your terminal.`,
		Run: func(cmd *cobra.Command, args []string) {
			if err := run(); err != nil {
				log.Fatal(err)
			}
		},
	}

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("lazyapi version %s (built %s)\n", version, buildDate)
		},
	})

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	appConfig, err := app.NewAppConfig("lazyapi", version, buildDate)
	if err != nil {
		return err
	}

	application, err := app.NewApp(appConfig)
	if err != nil {
		return err
	}

	return application.Run()
}
