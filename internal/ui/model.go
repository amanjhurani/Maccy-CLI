package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/you/clipd/internal/clipboard"
	"github.com/you/clipd/internal/history"
	"github.com/you/clipd/internal/types"
)

var (
	bg      = lipgloss.Color("#0e0e10")
	bg2     = lipgloss.Color("#18181c")
	bg3     = lipgloss.Color("#22222a")
	border  = lipgloss.Color("#2e2e3a")
	green   = lipgloss.Color("#4ade80")
	dim     = lipgloss.Color("#6b7280")
	textCol = lipgloss.Color("#e2e8f0")
	blue    = lipgloss.Color("#60a5fa")
	amber   = lipgloss.Color("#fbbf24")
	red     = lipgloss.Color("#f87171")
	purple  = lipgloss.Color("#a78bfa")
	selBg   = lipgloss.Color("#1e3a5f")
)

var (
	promptStyle = lipgloss.NewStyle().Foreground(green).Bold(true)

	selectedRow = lipgloss.NewStyle().
			Background(selBg).
			Foreground(textCol).
			Bold(true)

	normalRow = lipgloss.NewStyle().
			Foreground(textCol)

	dimStyle = lipgloss.NewStyle().Foreground(dim)
	greenSt  = lipgloss.NewStyle().Foreground(green)
	blueSt   = lipgloss.NewStyle().Foreground(blue)
	amberSt  = lipgloss.NewStyle().Foreground(amber)
	redSt    = lipgloss.NewStyle().Foreground(red)
	purpleSt = lipgloss.NewStyle().Foreground(purple)

	toastStyle = lipgloss.NewStyle().
			Background(green).
			Foreground(lipgloss.Color("#000")).
			Padding(0, 2).
			Bold(true)
)

type clipboardMsg string
type toastClearMsg struct{}

type Model struct {
	store    *history.Store
	watcher  *clipboard.Watcher
	input    textinput.Model
	entries  []types.Entry
	filtered []types.Entry
	cursor   int
	width    int
	height   int
	toast    string
}

func New(store *history.Store, watcher *clipboard.Watcher) *Model {
	ti := textinput.New()
	ti.Placeholder = "fuzzy search…"
	ti.Focus()
	ti.CharLimit = 256

	m := &Model{store: store, watcher: watcher, input: ti}
	m.reload()
	return m
}

func (m *Model) reload() {
	entries, _ := m.store.All()
	m.entries = entries
	m.applyFilter()
}

func (m *Model) applyFilter() {
	q := strings.ToLower(m.input.Value())

	if q == "" {
		m.filtered = m.entries
	} else {
		m.filtered = nil
		for _, e := range m.entries {
			if strings.Contains(strings.ToLower(e.Text), q) {
				m.filtered = append(m.filtered, e)
			}
		}
	}

	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.waitForClipboard(),
	)
}

func (m *Model) waitForClipboard() tea.Cmd {
	return func() tea.Msg {
		text := <-m.watcher.Ch
		return clipboardMsg(text)
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case clipboardMsg:
		_ = m.store.Add(string(msg))
		m.reload()
		return m, m.waitForClipboard()

	case toastClearMsg:
		m.toast = ""

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.watcher.Stop()
			return m, tea.Quit

		case "esc":
			m.input.SetValue("")
			m.applyFilter()

		case "up", "ctrl+k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "ctrl+j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}

		case "enter":
			m.copySelected()

		case ".":
			if m.input.Value() == "" {
				m.togglePin()
			} else {
				m.input, cmd = m.input.Update(msg)
				m.applyFilter()
				return m, cmd
			}

		case "d":
			if m.input.Value() == "" {
				m.deleteSelected()
			} else {
				m.input, cmd = m.input.Update(msg)
				m.applyFilter()
				return m, cmd
			}

		case "C":
			_ = m.store.Clear()
			m.reload()
			m.showToast("history cleared")

		case "e":
			if m.input.Value() == "" {
				m.exportAll()
			} else {
				m.input, cmd = m.input.Update(msg)
				m.applyFilter()
				return m, cmd
			}

		default:
			m.input, cmd = m.input.Update(msg)
			m.applyFilter()
			return m, cmd
		}
	}

	return m, cmd
}

func (m *Model) copySelected() {
	if len(m.filtered) == 0 {
		return
	}
	e := m.filtered[m.cursor]
	_ = clipboard.WriteToClipboard(e.Text)
	m.showToast("copied")
}

func (m *Model) togglePin() {
	if len(m.filtered) == 0 {
		return
	}
	e := m.filtered[m.cursor]
	_ = m.store.TogglePin(e.ID)
	m.reload()
	if e.Pinned {
		m.showToast("unpinned")
	} else {
		m.showToast("pinned")
	}
}

func (m *Model) deleteSelected() {
	if len(m.filtered) == 0 {
		return
	}
	e := m.filtered[m.cursor]
	_ = m.store.Delete(e.ID)
	m.reload()
	m.showToast("deleted")
}

func (m *Model) exportAll() {
	var sb strings.Builder
	for i, e := range m.entries {
		sb.WriteString(fmt.Sprintf("[%d] [%s] %s\n", i+1, e.Type, e.Text))
	}
	_ = clipboard.WriteToClipboard(sb.String())
	m.showToast("exported")
}

func (m *Model) showToast(s string) {
	m.toast = s
}

func (m *Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	// var b strings.Builder

	header := promptStyle.Render("❯ ") + m.input.View()

	listHeight := m.height - 2
	if listHeight < 1 {
		listHeight = 1
	}

	start := 0
	if m.cursor >= listHeight {
		start = m.cursor - listHeight + 1
	}

	end := start + listHeight
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	lines := []string{}
	lines = append(lines, header)

	for i := start; i < end; i++ {
		e := m.filtered[i]
		line := m.renderRow(e, i)

		if i == m.cursor {
			lines = append(lines, selectedRow.Render(line))
		} else {
			lines = append(lines, normalRow.Render(line))
		}
	}

	if len(m.filtered) == 0 {
		lines = append(lines, dimStyle.Render("no results"))
	}

	if m.toast != "" {
		lines = append(lines, toastStyle.Render(" "+m.toast+" "))
	}

	content := strings.Join(lines, "\n")

	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Render(content)
}

func (m *Model) renderRow(e types.Entry, i int) string {
	idx := dimStyle.Render(fmt.Sprintf("%3d", i+1))

	pin := "  "
	if e.Pinned {
		pin = amberSt.Render("★ ")
	}

	typ := m.typeTag(e.Type)

	text := strings.ReplaceAll(e.Text, "\n", " ")
	// replace tabs with spaces to avoid weird alignment issues
	text = strings.ReplaceAll(text, "\t", "")

	t := dimStyle.Render(e.ShortTime())

	if len(text) > 40 {
		text = text[:40] + "..."
	} else if len(text) < 40 {
		text = text + strings.Repeat(" ", 40-len(text))
	}

	return fmt.Sprintf("%s %s%s  %-52s  %s", idx, pin, typ, text, t)
}

func (m *Model) typeTag(t types.EntryType) string {
	switch t {
	case types.TypeURL:
		return greenSt.Render("[url ]")
	case types.TypeCode:
		return amberSt.Render("[code]")
	case types.TypeCmd:
		return redSt.Render("[cmd ]")
	default:
		return purpleSt.Render("[text]")
	}
}
