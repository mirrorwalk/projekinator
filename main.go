package main

import (
    "fmt"

    tea "github.com/charmbracelet/bubbletea"
)

type model struct {
    choices      []string
    cursorIndex  int
}

func (menuModel model) Init() tea.Cmd {
    return nil
}

func (menuModel model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch keyMsg := msg.(type) {
    case tea.KeyMsg:
        switch keyMsg.String() {
        case "up", "k":
            if menuModel.cursorIndex > 0 {
                menuModel.cursorIndex--
            }
        case "down", "j":
            if menuModel.cursorIndex < len(menuModel.choices)-1 {
                menuModel.cursorIndex++
            }
        case "enter":
            return menuModel, tea.Quit
        case "q":
            return menuModel, tea.Quit
        }
    }
    return menuModel, nil
}

func (menuModel model) View() string {
    output := ""
    for index, choice := range menuModel.choices {
        if menuModel.cursorIndex == index {
            output += "> " + choice + "\n"
        } else {
            output += "  " + choice + "\n"
        }
    }

	output += "\nPress Enter to select, q to quit.\n"
    return output
}

func main() {
    initialModel := model{choices: []string{"Apple", "Banana", "Cherry"}}
    program := tea.NewProgram(initialModel)
    finalModel, _ := program.Run()
    selectedChoice := finalModel.(model).choices[finalModel.(model).cursorIndex]
    fmt.Printf("Selected: %s\n", selectedChoice)
}
