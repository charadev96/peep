package table

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Model struct {
	KeyMap      KeyMap
	Title       string
	ScrollAhead int

	cursor int
	rows   []string
	focus  bool
	styles Styles

	viewport viewport.Model
}

type KeyMap struct {
	LineUp   key.Binding
	LineDown key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	ToTop    key.Binding
	ToBottom key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		LineUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		LineDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
			key.WithHelp("pgdn", "page down"),
		),
		ToTop: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "to top"),
		),
		ToBottom: key.NewBinding(
			key.WithKeys("G"),
			key.WithHelp("G", "to bottom"),
		),
	}
}

type Styles struct {
	Base   lipgloss.Style
	Title  lipgloss.Style
	Cell   lipgloss.Style
	Cursor lipgloss.Style
}

func DefaultStyles() Styles {
	return Styles{
		Base: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("0")),

		Title: lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1).
			Foreground(lipgloss.Color("6")),

		Cell: lipgloss.NewStyle().
			Padding(0, 1),

		Cursor: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("0")),
	}
}

type Option func(*Model)

func New(opts ...Option) Model {
	m := Model{
		KeyMap: DefaultKeyMap(),

		cursor:   0,
		styles:   DefaultStyles(),
		viewport: viewport.New(viewport.WithHeight(16)),
	}

	for _, opt := range opts {
		opt(&m)
	}

	m.UpdateViewport()

	return m
}

func WithKeyMap(km KeyMap) Option {
	return func(m *Model) {
		m.KeyMap = km
	}
}

func WithScrollAhead(a int) Option {
	return func(m *Model) {
		m.ScrollAhead = a
	}
}

func WithTitle(t string) Option {
	return func(m *Model) {
		m.Title = t
	}
}

func WithRows(rows []string) Option {
	return func(m *Model) {
		m.rows = rows
	}
}

func WithHeight(h int) Option {
	return func(m *Model) {
		m.viewport.SetHeight(h)
	}
}

func WithWidth(w int) Option {
	return func(m *Model) {
		m.viewport.SetWidth(w)
	}
}

func WithFocused(f bool) Option {
	return func(m *Model) {
		m.focus = f
	}
}

func WithStyles(s Styles) Option {
	return func(m *Model) {
		m.styles = s
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focus {
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.KeyMap.LineUp):
			m.ToPrevious(1)
		case key.Matches(msg, m.KeyMap.LineDown):
			m.ToNext(1)
		case key.Matches(msg, m.KeyMap.PageUp):
			m.ToPrevious(m.viewport.Height())
		case key.Matches(msg, m.KeyMap.PageDown):
			m.ToNext(m.viewport.Height())
		case key.Matches(msg, m.KeyMap.ToTop):
			m.ToTop()
		case key.Matches(msg, m.KeyMap.ToBottom):
			m.ToBottom()
		}
	}
	return m, nil
}

func (m Model) View() string {
	c := lipgloss.NewCompositor(
		lipgloss.NewLayer(
			m.styles.Base.Render(m.viewport.View()),
		),
	)

	if m.Title != "" {
		c.AddLayers(lipgloss.NewLayer(
			m.styles.Title.Render(m.viewTitle()),
		).X(1).Z(2))
	}

	return c.Render()
}

func (m *Model) viewTitle() string {
	s := m.Title
	s = ansi.TruncateLeft(s, -m.Width()+ansi.StringWidth(s)+3, "…")
	return s
}

func (m *Model) viewRows() []string {
	rows := make([]string, 0, len(m.rows))
	for i, s := range m.rows {
		base := lipgloss.NewStyle().
			Width(m.Width()).
			MaxWidth(m.Width()).
			Inline(true)
		s = ansi.Truncate(s, m.Width()-2, "…")
		s = base.Render(s)
		s = m.styles.Cell.Render(s)
		if i == m.cursor {
			s = m.styles.Cursor.Render(s)
		}
		rows = append(rows, s)
	}
	return rows
}

func (m *Model) UpdateViewport() {
	m.viewport.SetContentLines(m.viewRows())
	rel := m.cursor - m.viewport.YOffset()
	height := m.viewport.Height()

	if rel < (1 + m.ScrollAhead) {
		m.viewport.ScrollUp(m.ScrollAhead - rel)
	} else if rel >= (height - m.ScrollAhead) {
		m.viewport.ScrollDown(1 + rel - height + m.ScrollAhead)
	}
}

func (m Model) Focused() bool {
	return m.focus
}

func (m Model) AtTop() bool {
	return m.viewport.AtTop()
}

func (m Model) AtBottom() bool {
	return m.viewport.AtBottom()
}

func (m Model) Height() int {
	return m.viewport.Height()
}

func (m Model) Width() int {
	return m.viewport.Width()
}

func (m Model) Cursor() int {
	return m.cursor
}

func (m Model) Rows() []string {
	return m.rows
}

func (m Model) RowAtCursor() string {
	if len(m.rows) == 0 {
		return ""
	}
	return m.rows[m.cursor]
}

func (m *Model) Focus() {
	m.focus = true
	m.UpdateViewport()
}

func (m *Model) Blur() {
	m.focus = false
	m.UpdateViewport()
}

func (m *Model) SetRows(r []string) {
	m.rows = r
	m.cursor = clamp(m.cursor, 0, len(m.rows)-1)
	m.UpdateViewport()
}

func (m *Model) SetWidth(w int) {
	m.viewport.SetWidth(w)
	m.UpdateViewport()
}

func (m *Model) SetHeight(h int) {
	m.viewport.SetHeight(h)
	m.UpdateViewport()
}

func (m *Model) SetStyles(s Styles) {
	m.styles = s
	m.UpdateViewport()
}

func (m *Model) SetCursor(n int) {
	m.cursor = clamp(n, 0, len(m.rows)-1)
	m.UpdateViewport()
}

func (m *Model) ToPrevious(n int) {
	m.cursor = clamp(m.cursor-n, 0, len(m.rows)-1)
	m.UpdateViewport()
}

func (m *Model) ToNext(n int) {
	m.cursor = clamp(m.cursor+n, 0, len(m.rows)-1)
	m.UpdateViewport()
}

func (m *Model) ToBottom() {
	m.cursor = len(m.rows) - 1
	m.UpdateViewport()
}

func (m *Model) ToTop() {
	m.cursor = 0
	m.UpdateViewport()
}

func clamp(v, low, high int) int {
	return min(max(v, low), high)
}
