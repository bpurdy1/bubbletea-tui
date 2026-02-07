package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/bpurdy1/bubbletea-tui/pkg/command"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2).Bold(true).Foreground(lipgloss.Color("170"))
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	resultStyle       = lipgloss.NewStyle().MarginLeft(2).Foreground(lipgloss.Color("34"))
	breadcrumbStyle   = lipgloss.NewStyle().MarginLeft(2).Foreground(lipgloss.Color("241"))
)

type nodeDelegate struct{}

func (d nodeDelegate) Height() int                             { return 1 }
func (d nodeDelegate) Spacing() int                            { return 0 }
func (d nodeDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d nodeDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	node, ok := listItem.(*command.Node)
	if !ok {
		return
	}

	suffix := ""
	if !node.IsLeaf() {
		suffix = " >"
	}

	line := fmt.Sprintf("%d. %s — %s%s", index+1, node.Cmd.Name(), node.Cmd.Short, suffix)

	if index == m.Index() {
		fmt.Fprint(w, selectedItemStyle.Render("> "+line))
	} else {
		fmt.Fprint(w, itemStyle.Render(line))
	}
}

// Model is the top-level bubbletea model for the TUI menu.
type Model struct {
	root   *command.Node
	stack  []*command.Node
	list   list.Model
	result string
	quit   bool
	width  int
	height int
}

// NewModel creates a Model starting at the root of the given menu tree.
func NewModel(root *command.Node) Model {
	m := Model{
		root:  root,
		stack: []*command.Node{root},
	}
	m.list = m.buildList(root)
	return m
}

func (m *Model) buildList(node *command.Node) list.Model {
	items := make([]list.Item, len(node.Children))
	for i, child := range node.Children {
		items[i] = child
	}

	l := list.New(items, nodeDelegate{}, 60, 14)
	l.Title = node.Cmd.Name()
	l.Styles.Title = titleStyle
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)

	if m.width > 0 {
		l.SetWidth(m.width)
		l.SetHeight(m.height - 4)
	}

	return l
}

func (m *Model) currentNode() *command.Node {
	return m.stack[len(m.stack)-1]
}

func (m *Model) breadcrumb() string {
	parts := make([]string, len(m.stack))
	for i, n := range m.stack {
		parts[i] = n.Cmd.Name()
	}
	return strings.Join(parts, " > ")
}

func (m *Model) pushNode(node *command.Node) {
	m.stack = append(m.stack, node)
	m.list = m.buildList(node)
	m.result = ""
}

func (m *Model) popNode() bool {
	if len(m.stack) <= 1 {
		return false
	}
	m.stack = m.stack[:len(m.stack)-1]
	m.list = m.buildList(m.currentNode())
	m.result = ""
	return true
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 4)
		return m, nil

	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch msg.String() {
		case "q", "ctrl+c":
			m.quit = true
			return m, tea.Quit

		case "esc", "backspace":
			if !m.popNode() {
				m.quit = true
				return m, tea.Quit
			}
			return m, nil

		case "enter":
			selected, ok := m.list.SelectedItem().(*command.Node)
			if !ok {
				return m, nil
			}

			if !selected.IsLeaf() {
				m.pushNode(selected)
				return m, nil
			}

			if selected.HasAction() {
				if err := selected.Cmd.RunE(selected.Cmd, nil); err != nil {
					m.result = fmt.Sprintf("Error: %v", err)
				} else {
					m.result = fmt.Sprintf("Ran: %s", selected.Cmd.Name())
				}
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.quit {
		return ""
	}

	var b strings.Builder

	if len(m.stack) > 1 {
		b.WriteString(breadcrumbStyle.Render(m.breadcrumb()))
		b.WriteString("\n\n")
	}

	b.WriteString(m.list.View())

	if m.result != "" {
		b.WriteString("\n")
		b.WriteString(resultStyle.Render(m.result))
	}

	return b.String()
}
