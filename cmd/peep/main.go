package main

import (
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/charadev96/peep/internal/peep"
)

func main() {
	log.SetFlags(0)

	p := peep.New(
		peep.WithHeight(8),
		peep.WithWidth(32),
		peep.WithTableOptions(
			peep.WithTScrollAhead(1),
		),
	)

	pg := tea.NewProgram(p)
	if _, err := pg.Run(); err != nil {
		log.Fatalf("error: %w", err)
	}
}
