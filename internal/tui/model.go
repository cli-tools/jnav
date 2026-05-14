package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/cli-tools/jnav/internal/document"
	"github.com/cli-tools/jnav/internal/jq"
	"github.com/cli-tools/jnav/internal/render"
)

type mode int

const (
	modeNormal mode = iota
	modeFilter
)

// Model is the Bubble Tea application model.
type Model struct {
	doc    *document.Document
	engine jq.Engine

	root     *document.Node
	scope    *document.Node
	label    string
	history  []viewState
	filtered *document.Node
	filter   string
	input    string
	err      string
	status   string
	folded   map[string]bool
	rows     []render.Row
	cursor   int
	offset   int
	width    int
	height   int
	mode     mode
}

type viewState struct {
	scope    *document.Node
	label    string
	filtered *document.Node
	filter   string
	folded   map[string]bool
	cursor   int
	offset   int
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#2F6F73"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
	activeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2F6F73"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#B91C1C"))
)

// New creates a TUI model.
func New(doc *document.Document, engine jq.Engine) Model {
	m := Model{
		doc:    doc,
		engine: engine,
		root:   doc.Root,
		scope:  doc.Root,
		label:  "$",
		folded: map[string]bool{},
		status: "ready",
	}
	m.refresh()
	return m
}

// Init initializes the model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles one TUI message.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clamp()
		return m, nil
	case tea.KeyMsg:
		if m.mode == modeFilter {
			return m.updateFilter(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "j", "down":
		m.cursor++
	case "k", "up":
		m.cursor--
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rows) - 1
	case "z":
		m.toggleFold()
	case "enter", "l", "right":
		m.enterScope()
	case "h", "left", "backspace", "u":
		m.leaveScope()
	case "/":
		m.mode = modeFilter
		m.input = m.filter
		m.err = ""
	case "esc":
		m.filter = ""
		m.input = ""
		m.filtered = nil
		m.err = ""
		m.status = "filter cleared"
		m.refresh()
	}
	m.clamp()
	return m, nil
}

func (m Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.mode = modeNormal
		m.input = ""
	case tea.KeyEnter:
		m.applyFilter()
		m.mode = modeNormal
	case tea.KeyBackspace:
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
	case tea.KeyRunes:
		m.input += msg.String()
	case tea.KeySpace:
		m.input += " "
	case tea.KeyCtrlC:
		return m, tea.Quit
	}
	return m, nil
}

// View renders the application.
func (m Model) View() string {
	if m.width == 0 {
		m.width = 80
	}
	if m.height == 0 {
		m.height = 24
	}
	bodyHeight := max(1, m.height-4)
	var b strings.Builder

	kind := "JSON"
	if m.doc.JSONL {
		kind = "JSONL as array"
	}
	header := fmt.Sprintf("jnav %s  %s  scope %s", filepath.Base(m.doc.Path), kind, m.scopeLabel())
	b.WriteString(titleStyle.Render(trimWidth(header, m.width)))
	b.WriteByte('\n')

	start, end := m.visibleRange(bodyHeight)
	for i := start; i < end; i++ {
		row := m.rows[i]
		line := strings.Repeat("  ", row.Depth) + row.Label
		line = trimWidth(line, m.width)
		if i == m.cursor && m.mode == modeNormal {
			b.WriteString(activeStyle.Width(m.width).Render(line))
		} else if row.Ellipsis {
			b.WriteString(mutedStyle.Render(line))
		} else {
			b.WriteString(line)
		}
		b.WriteByte('\n')
	}
	for i := end - start; i < bodyHeight; i++ {
		b.WriteByte('\n')
	}

	if m.mode == modeFilter {
		b.WriteString(activeStyle.Render("/" + m.input))
	} else if m.err != "" {
		b.WriteString(errorStyle.Render(trimWidth(m.err, m.width)))
	} else {
		help := "j/k move  enter/l scope  h/u back  z fold  / jq  esc clear  q quit"
		if m.filter != "" {
			help = "filter " + m.filter + "  " + help
		}
		b.WriteString(mutedStyle.Render(trimWidth(help, m.width)))
	}
	return b.String()
}

func (m *Model) toggleFold() {
	if len(m.rows) == 0 {
		return
	}
	row := m.rows[m.cursor]
	if !row.Expandable {
		return
	}
	key := strings.Join(row.Path, "\x00")
	m.folded[key] = !m.folded[key]
	m.refresh()
}

func (m *Model) enterScope() {
	if len(m.rows) == 0 {
		return
	}
	row := m.rows[m.cursor]
	if !row.Expandable || row.Ellipsis {
		return
	}
	next, ok := m.currentRoot().At(row.Path)
	if !ok {
		return
	}
	m.history = append(m.history, viewState{
		scope:    m.scope,
		label:    m.label,
		filtered: m.filtered,
		filter:   m.filter,
		folded:   cloneFolded(m.folded),
		cursor:   m.cursor,
		offset:   m.offset,
	})
	m.scope = next
	m.filtered = nil
	m.filter = ""
	m.err = ""
	m.label += pathSuffix(row.Path)
	m.cursor = 0
	m.offset = 0
	m.folded = map[string]bool{}
	m.refresh()
}

func (m *Model) leaveScope() {
	if len(m.history) == 0 {
		return
	}
	last := m.history[len(m.history)-1]
	m.history = m.history[:len(m.history)-1]
	m.scope = last.scope
	m.label = last.label
	m.filtered = last.filtered
	m.filter = last.filter
	m.err = ""
	m.cursor = last.cursor
	m.offset = last.offset
	m.folded = last.folded
	m.refresh()
}

func (m *Model) applyFilter() {
	expr := strings.TrimSpace(m.input)
	if expr == "" {
		m.filter = ""
		m.filtered = nil
		m.err = ""
		m.status = "filter cleared"
		m.refresh()
		return
	}
	input, err := m.scope.JSON()
	if err != nil {
		m.err = err.Error()
		return
	}
	results, err := m.engine.Eval(context.Background(), expr, input)
	if err != nil {
		m.err = err.Error()
		return
	}
	node, err := parseResults(results)
	if err != nil {
		m.err = err.Error()
		return
	}
	m.filter = expr
	m.filtered = node
	m.err = ""
	m.status = fmt.Sprintf("%d result(s)", len(results))
	m.cursor = 0
	m.offset = 0
	m.folded = map[string]bool{}
	m.refresh()
}

func parseResults(results [][]byte) (*document.Node, error) {
	if len(results) == 1 {
		return document.ParseJSON(results[0])
	}
	root := &document.Node{Kind: document.Array}
	for i, result := range results {
		node, err := document.ParseJSON(result)
		if err != nil {
			return nil, fmt.Errorf("parse jq result %d: %w", i+1, err)
		}
		root.Array = append(root.Array, node)
	}
	return root, nil
}

func (m *Model) refresh() {
	m.rows = render.Rows(m.currentRoot(), m.folded)
	m.clamp()
}

func (m Model) currentRoot() *document.Node {
	if m.filtered != nil {
		return m.filtered
	}
	return m.scope
}

func (m *Model) clamp() {
	if len(m.rows) == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	bodyHeight := max(1, m.height-4)
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+bodyHeight {
		m.offset = m.cursor - bodyHeight + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m Model) visibleRange(height int) (int, int) {
	start := m.offset
	end := min(len(m.rows), start+height)
	return start, end
}

func (m Model) scopeLabel() string {
	return m.label
}

func pathSuffix(path []string) string {
	var b strings.Builder
	for _, seg := range path {
		if _, err := fmt.Sscanf(seg, "%d", new(int)); err == nil {
			b.WriteString("[")
			b.WriteString(seg)
			b.WriteString("]")
		} else {
			b.WriteString(".")
			b.WriteString(seg)
		}
	}
	return b.String()
}

func cloneFolded(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func trimWidth(s string, width int) string {
	if width <= 0 || len(s) <= width {
		return s
	}
	if width <= 3 {
		return s[:width]
	}
	return s[:width-3] + "..."
}
