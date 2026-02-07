package cli

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/bpurdy1/bubbletea-tui/pkg/command"
	"github.com/bpurdy1/bubbletea-tui/pkg/tui"
	"github.com/bpurdy1/bubbletea-tui/pkg/tui/menus"
)

// buildCobraTree recursively wires the node tree into cobra parent-child
// relationships. Each node already holds a fully configured *cobra.Command.
func buildCobraTree(node *command.Node) {
	for _, child := range node.Children {
		node.Cmd.AddCommand(child.Cmd)
		buildCobraTree(child)
	}
}

// NewRootCmd builds the full cobra command tree from the menu tree.
func NewRootCmd() *command.Node {
	tree := menus.MenuTree()
	buildCobraTree(tree)

	// Override root RunE to launch the TUI when no subcommand is given.
	tree.Cmd.RunE = func(cmd *cobra.Command, args []string) error {
		p := tea.NewProgram(
			tui.NewModel(tree),
			tea.WithAltScreen(),
		)
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("TUI error: %w", err)
		}
		return nil
	}

	return tree
}

// Execute builds and runs the root command.
func Execute() {
	if err := NewRootCmd().Cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
