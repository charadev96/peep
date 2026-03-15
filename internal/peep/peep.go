package peep

import (
	"os"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/charadev96/peep/internal/table"
)

type Model struct {
	KeyMap KeyMap

	cwd  string
	dirs map[string]*DirContext

	table table.Model
}

type KeyMap struct {
	WalkIn  key.Binding
	WalkOut key.Binding

	Quit key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		WalkIn: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "walk in"),
		),
		WalkOut: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "walk out"),
		),

		Quit: key.NewBinding(
			key.WithKeys("ctrl+c", "q"),
			key.WithHelp("ctrl+c/q", "quit"),
		),
	}
}

type Option func(*Model)

func New(opts ...Option) Model {
	wd, err := os.Getwd()
	if err != nil {
		wd = "/"
	}

	m := Model{
		KeyMap: DefaultKeyMap(),

		cwd:  wd,
		dirs: make(map[string]*DirContext),
		table: table.New(
			table.WithFocused(true),
		),
	}

	for _, opt := range opts {
		opt(&m)
	}

	return m
}

func WithKeyMap(km KeyMap) Option {
	return func(m *Model) {
		m.KeyMap = km
	}
}

func WithCWD(path string) Option {
	return func(m *Model) {
		m.cwd = path
	}
}

func WithHeight(h int) Option {
	return func(m *Model) {
		m.table.SetHeight(h)
	}
}

func WithWidth(w int) Option {
	return func(m *Model) {
		m.table.SetWidth(w)
	}
}

func WithTableOptions(opts ...TableOption) Option {
	return func(m *Model) {
		for _, opt := range opts {
			opt(&m.table)
		}
	}
}

type TableOption func(*table.Model)

func WithTKeyMap(km table.KeyMap) TableOption {
	return func(m *table.Model) {
		m.KeyMap = km
	}
}

func WithTScrollAhead(v int) TableOption {
	return func(m *table.Model) {
		m.ScrollAhead = v
	}
}

func WithTStyles(s table.Styles) TableOption {
	return func(m *table.Model) {
		m.SetStyles(s)
	}
}

type ErrMsg struct {
	err error
}

func (e ErrMsg) Error() string {
	return e.err.Error()
}

func (m Model) Init() tea.Cmd {
	return m.WalkTo(m.cwd)
}

func (m *Model) applyWalk(msg WalkMsg) {
	if _, ok := m.dirs[m.cwd]; !ok {
		m.dirs[m.cwd] = &DirContext{}
	}
	m.dirs[m.cwd].UpdateFromState(m)

	rows := make([]string, 0, len(msg.Entries))
	for _, e := range msg.Entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		rows = append(rows, name)
	}

	m.cwd = msg.To
	m.table.SetRows(rows)
	m.table.Title = m.cwd
	msg.Context.Apply(m)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case WalkMsg:
		m.applyWalk(msg)
	case ErrMsg:
		return m, tea.Batch(
			tea.Printf("error: %s", msg),
		)
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.KeyMap.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.KeyMap.WalkIn):
			return m, m.WalkTo(m.table.RowAtCursor())
		case key.Matches(msg, m.KeyMap.WalkOut):
			return m, m.WalkTo("..")
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	s := m.table.View() + "\n"
	return tea.NewView(s)
}

func (m Model) GetCWD() string {
	return m.cwd
}
