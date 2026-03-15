package peep

import (
	"os"
	"path/filepath"
	"slices"

	"charm.land/bubbletea/v2"
)

type DirContext struct {
	Cursor string
}

func (c *DirContext) UpdateFromState(m *Model) {
	c.Cursor = m.table.RowAtCursor()
}

func (c DirContext) Apply(m *Model) {
	if i := slices.Index(m.table.Rows(), c.Cursor); i != -1 {
		m.table.SetCursor(i)
	}
}

type PeekMsg struct {
	Entries []os.DirEntry
}

func (m Model) Peek(path string) tea.Msg {
	e, err := os.ReadDir(path)
	if err != nil {
		return ErrMsg{err}
	}
	return PeekMsg{e}
}

type WalkMsg struct {
	To      string
	Entries []os.DirEntry
	Context *DirContext
}

func (m Model) WalkTo(path string) tea.Cmd {
	return func() tea.Msg {
		var abs, rel string
		path = filepath.Clean(path)

		if filepath.IsAbs(path) {
			abs = path
			p, err := filepath.Rel(m.cwd, path)
			if err == nil {
				rel = p
			}
		} else {
			rel = path
			abs = filepath.Join(m.cwd, rel)
		}

		info, err := os.Stat(abs)
		if err != nil {
			return ErrMsg{err}
		}
		if !info.IsDir() {
			return nil
		}

		msg := m.Peek(abs)
		switch msg := msg.(type) {
		case PeekMsg:
			from := m.cwd
			ctx := &DirContext{}
			c, ok := m.dirs[abs]
			if ok {
				ctx = c
			}

			if rel == ".." {
				if i := slices.IndexFunc(msg.Entries, func(e os.DirEntry) bool {
					return e.Name() == from
				}); i != -1 {
					ctx.Cursor = from
				}
			}

			return WalkMsg{
				To:      abs,
				Entries: msg.Entries,
				Context: ctx,
			}
		case ErrMsg:
			return msg
		}
		return nil
	}
}
