package main

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "github.com/charmbracelet/lipgloss"
	figure "github.com/common-nighthawk/go-figure"
)

type model struct {
	choices  []string
	cursor   int
	selected int
}

func initialModel() model {
	return model{
		choices:  []string{"CLI", "Telegram"},
		selected: -1,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case "enter", "space":
			if m.selected == m.cursor {
				m.selected = -1
			} else {
				m.selected = m.cursor
			}
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	fig := figure.NewFigure("STEWARD", "block", true)
	text := fig.String()

	// Replace every non-space, non-newline character with a solid block
	var sb strings.Builder
	for _, r := range text {
		if r == '\n' || r == ' ' {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('█')
		}
	}
	filled := sb.String()

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#e6e6e6"))

	s := fmt.Sprintf("%s\nSelect your mode:\n", style.Render(filled))

	for i, choice := range m.choices {

		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := " "
		if m.selected == i {
			selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#0fbc5f"))
			checked = selectedStyle.Render("x")
			choice = selectedStyle.Render(choice)
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	s += "\nPress q to quit.\n"

	return tea.NewView(s)
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("There's been an error: %v", err)
		os.Exit(1)
	}
}
