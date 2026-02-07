package command

import "github.com/spf13/cobra"

// Node represents a single node in the menu tree.
// It embeds a full cobra.Command so all CLI settings (flags, aliases,
// args validation, examples, etc.) are available directly.
// Children provide the tree structure for nested menus.
type Node struct {
	Cmd      *cobra.Command
	Children []*Node
}

// IsLeaf returns true when the node has no children.
func (n *Node) IsLeaf() bool { return len(n.Children) == 0 }

// HasAction returns true when the command has a RunE handler.
func (n *Node) HasAction() bool { return n.Cmd.RunE != nil }

// FilterValue satisfies the bubbles list.Item interface.
func (n *Node) FilterValue() string { return n.Cmd.Name() }

// Title satisfies the bubbles list.DefaultItem interface.
func (n *Node) Title() string { return n.Cmd.Name() }
