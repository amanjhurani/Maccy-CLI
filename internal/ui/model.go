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

// ── palette ───────────────────────────────────────────────────────────────────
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

// ── styles ────────────────────────────────────────────────────────────────────
var (
	titleStyle = lipgloss.NewStyle().
			Background(bg2).
			Foreground(dim).
			Padding(0, 1).
			Bold(false)

	promptStyle = lipgloss.NewStyle().Foreground(green).Bold(true)

	tabActive = lipgloss.NewStyle().
			Foreground(green).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(green).
			Padding(0, 1)

	tabInactive = lipgloss.NewStyle().
			Foreground(dim).
			Padding(0, 1)

	selectedRow = lipgloss.NewStyle().
			Background(selBg).
			Foreground(textCol).
			Bold(true)

	normalRow = lipgloss.NewStyle().
			Foreground(textCol)

	dimStyle  = lipgloss.NewStyle().Foreground(dim)
	greenSt   = lipgloss.NewStyle().Foreground(green)
	blueSt    = lipgloss.NewStyle().Foreground(blue)
	amberSt   = lipgloss.NewStyle().Foreground(amber)
	redSt     = lipgloss.NewStyle().Foreground(red)
	purpleSt  = lipgloss.NewStyle().Foreground(purple)

	previewBox = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(border).
			Padding(0, 1).
			Foreground(textCol)

	statusStyle = lipgloss.NewStyle().
			Background(bg2).
			Foreground(dim).
			Padding(0, 1)

	toastStyle = lipgloss.NewStyle().
			Background(green).
			Foreground(lipgloss.Color("#000")).
			Padding(0, 2).
			Bold(true)
)

// ── tab definitions ───────────────────────────────────────────────────────────
type Tab int

const (
	TabAll Tab = iota
	TabPinned
	TabText
	TabURL
	TabCode
	TabCmd
)

var tabNames = []string{"all", "pinned", "text", "url", "code", "cmd"}

// ── messages ──────────────────────────────────────────────────────────────────
type clipboardMsg string
type toastClearMsg struct{}

// ── model ─────────────────────────────────────────────────────────────────────
type Model struct {
	store    *history.Store
	watcher  *clipboard.Watcher
	input    textinput.Model
	entries  []types.Entry
	filtered []types.Entry
	cursor   int
	tab      Tab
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
	var pool []types.Entry

	switch m.tab {
	case TabPinned:
		for _, e := range m.entries {
			if e.Pinned {
				pool = append(pool, e)
			}
		}
	case TabText:
		for _, e := range m.entries {
			if e.Type == types.TypeText {
				pool = append(pool, e)
			}
		}
	case TabURL:
		for _, e := range m.entries {
			if e.Type == types.TypeURL {
				pool = append(pool, e)
			}
		}
	case TabCode:
		for _, e := range m.entries {
			if e.Type == types.TypeCode {
				pool = append(pool, e)
			}
		}
	case TabCmd:
		for _, e := range m.entries {
			if e.Type == types.TypeCmd {
				pool = append(pool, e)
			}
		}
	default:
		pool = m.entries
	}

	if q == "" {
		m.filtered = pool
	} else {
		m.filtered = nil
		for _, e := range pool {
			if strings.Contains(strings.ToLower(e.Text), q) {
				m.filtered = append(m.filtered, e)
			}
		}
	}

	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

// ── bubbletea interface ───────────────────────────────────────────────────────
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
		// Search input gets letters unless it's a control key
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

		case "p":
			if !m.input.Focused() || m.input.Value() == "" {
				m.togglePin()
			} else {
				m.input, cmd = m.input.Update(msg)
				m.applyFilter()
				return m, cmd
			}

		case "d":
			if !m.input.Focused() || m.input.Value() == "" {
				m.deleteSelected()
			} else {
				m.input, cmd = m.input.Update(msg)
				m.applyFilter()
				return m, cmd
			}

		case "C":
			_ = m.store.Clear()
			m.reload()
			m.showToast("history cleared (pinned kept)")

		case "e":
			if m.input.Value() == "" {
				m.exportAll()
			} else {
				m.input, cmd = m.input.Update(msg)
				m.applyFilter()
				return m, cmd
			}

		case "tab":
			m.tab = Tab((int(m.tab) + 1) % len(tabNames))
			m.cursor = 0
			m.applyFilter()

		case "shift+tab":
			m.tab = Tab((int(m.tab) - 1 + len(tabNames)) % len(tabNames))
			m.cursor = 0
			m.applyFilter()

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
	m.showToast("copied!")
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
		m.showToast("pinned ★")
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
	m.showToast("history exported to clipboard")
}

func (m *Model) showToast(s string) {
	m.toast = s
}

// ── view ──────────────────────────────────────────────────────────────────────
func (m *Model) View() string {
	var b strings.Builder

	// Title bar
	b.WriteString(titleStyle.Render(
		fmt.Sprintf(" clipd  %d entries", len(m.entries)),
	))
	b.WriteRune('\n')

	// Tab bar
	var tabs []string
	for i, name := range tabNames {
		if Tab(i) == m.tab {
			tabs = append(tabs, tabActive.Render(name))
		} else {
			tabs = append(tabs, tabInactive.Render(name))
		}
	}
	b.WriteString(strings.Join(tabs, ""))
	b.WriteRune('\n')

	// Search bar
	b.WriteString(promptStyle.Render("❯ "))
	b.WriteString(m.input.View())
	b.WriteString(dimStyle.Render(fmt.Sprintf("  %d/%d", len(m.filtered), len(m.entries))))
	b.WriteRune('\n')
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteRune('\n')

	// List
	listHeight := m.height - 14 // reserve space for header + preview + status
	if listHeight < 3 {
		listHeight = 3
	}
	start := 0
	if m.cursor >= listHeight {
		start = m.cursor - listHeight + 1
	}
	end := start + listHeight
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("  no results\n"))
	}

	for i := start; i < end; i++ {
		e := m.filtered[i]
		line := m.renderRow(e, i)
		if i == m.cursor {
			b.WriteString(selectedRow.Render(line))
		} else {
			b.WriteString(normalRow.Render(line))
		}
		b.WriteRune('\n')
	}

	b.WriteString(strings.Repeat("─", m.width))
	b.WriteRune('\n')

	// Preview
	b.WriteString(dimStyle.Render("PREVIEW\n"))
	preview := "—"
	if len(m.filtered) > 0 {
		preview = m.filtered[m.cursor].Text
		if len(preview) > 300 {
			preview = preview[:300] + "…"
		}
	}
	lines := strings.Split(preview, "\n")
	if len(lines) > 3 {
		lines = lines[:3]
		lines = append(lines, dimStyle.Render("…"))
	}
	for _, l := range lines {
		b.WriteString("  " + l + "\n")
	}

	b.WriteString(strings.Repeat("─", m.width))
	b.WriteRune('\n')

	// Status bar
	keys := []string{
		keyHint("↑↓", "navigate"),
		keyHint("↵", "copy"),
		keyHint("p", "pin"),
		keyHint("d", "delete"),
		keyHint("e", "export"),
		keyHint("C", "clear"),
		keyHint("tab", "switch tab"),
		keyHint("q", "quit"),
	}
	b.WriteString(strings.Join(keys, dimStyle.Render("  ")))

	// Toast
	if m.toast != "" {
		b.WriteString("\n\n" + toastStyle.Render(" "+m.toast+" "))
	}

	return b.String()
}

func (m *Model) renderRow(e types.Entry, i int) string {
	idx := dimStyle.Render(fmt.Sprintf("%3d", i+1))
	pin := "  "
	if e.Pinned {
		pin = amberSt.Render("★ ")
	}
	typ := m.typeTag(e.Type)
	text := e.Text
	maxW := m.width - 30
	if maxW < 10 {
		maxW = 10
	}
	if len(text) > maxW {
		text = text[:maxW] + "…"
	}
	text = strings.ReplaceAll(text, "\n", "↵")
	t := dimStyle.Render(e.ShortTime())
	return fmt.Sprintf("%s %s%s  %-40s  %s", idx, pin, typ, text, t)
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

func keyHint(key, label string) string {
	k := lipgloss.NewStyle().
		Background(bg3).
		Foreground(textCol).
		Padding(0, 1).
		Render(key)
	l := dimStyle.Render(" " + label)
	return k + l
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
