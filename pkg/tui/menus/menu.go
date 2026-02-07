package menus

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/bpurdy1/bubbletea-tui/pkg/command"
)

// MenuTree returns the root of the menu tree.
// This is the single source of truth for both TUI and CLI.
func MenuTree() *command.Node {
	return &command.Node{
		Cmd: &cobra.Command{
			Use:   "bubbletea-tui",
			Short: "A CLI/TUI application",
		},
		Children: []*command.Node{
			{
				Cmd: &cobra.Command{
					Use:   "status",
					Short: "Show current application status",
					RunE: func(cmd *cobra.Command, args []string) error {
						fmt.Println("Status: everything is running.")
						return nil
					},
				},
			},
			{
				Cmd: &cobra.Command{
					Use:   "deploy",
					Short: "Deploy commands",
					RunE: func(cmd *cobra.Command, args []string) error {
						fmt.Println("Deploying to default environment...")
						return nil
					},
				},
				Children: []*command.Node{
					{
						Cmd: &cobra.Command{
							Use:   "staging",
							Short: "Deploy to staging environment",
							RunE: func(cmd *cobra.Command, args []string) error {
								fmt.Println("Deploying to staging...")
								return nil
							},
						},
					},
					{
						Cmd: &cobra.Command{
							Use:   "production",
							Short: "Deploy to production environment",
							RunE: func(cmd *cobra.Command, args []string) error {
								fmt.Println("Deploying to production...")
								return nil
							},
						},
					},
				},
			},
			{
				Cmd: &cobra.Command{
					Use:   "config",
					Short: "View current configuration",
					RunE: func(cmd *cobra.Command, args []string) error {
						fmt.Println("Configuration loaded.")
						return nil
					},
				},
			},
			{
				Cmd: &cobra.Command{
					Use:   "logs",
					Short: "Tail application logs",
					RunE: func(cmd *cobra.Command, args []string) error {
						fmt.Println("Tailing logs...")
						return nil
					},
				},
			},
		},
	}
}
