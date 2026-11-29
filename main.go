package main

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	_ "embed"
	"fmt"
	"github.com/kabochadonut/coloric"
	"os"
	"strings"
)

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func initialModel() model {
	lines := make([]line, 6)
	for i := range lines {
		lines[i].chars = bytes.Repeat([]byte{' '}, 5)
		lines[i].states = make([]uint8, 5)
	}
	return model{
		cfg: config{
			gameState:  StatePlaying,
			alphaState: 0,
			colors: []*coloric.Color{
				cUnknown,
				cAbsent,
				cPresent,
				cCorrect,
			},
			targetWord: getRandomWord(getAnswers()),
		},
		board: board{
			lines: lines,
		},
		currentGuess: 0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:

		s := msg.String()
		currentLine := m.board.lines[m.currentGuess]
		switch s {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "backspace":
			if currentLine.current > 0 {
				m.board.lines[m.currentGuess].current--
				m.board.lines[m.currentGuess].chars[m.board.lines[m.currentGuess].current] = ' '
				break
			}
		case "enter":
			if m.cfg.gameState == StatePlaying {
				if m.board.lines[m.currentGuess].current == 5 && validGuess(m.board.lines[m.currentGuess].chars) {
					if !m.board.lines[m.currentGuess].submit([]byte(m.cfg.targetWord), &m.cfg.alphaState) {
						m.currentGuess++
						if m.currentGuess == 6 {
							m.currentGuess--
							m.cfg.gameState = StateLoss
						}
					} else {
						m.cfg.gameState = StateWin
					}
				}
			} else {
				m = initialModel()
			}
		default:
			if len(s) == 1 && s[0] >= 'a' && s[0] <= 'z' {
				if currentLine.current < 5 {
					currentLine.chars[currentLine.current] = s[0]
					m.board.lines[m.currentGuess].current++
					break
				}
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	// The header
	var b strings.Builder
	b.WriteString("\n\n   ")
	b.WriteString(m.cfg.colors[0].String(" Wordle "))
	b.WriteString("\n\n")
	for i, line := range m.board.lines {
		if i == m.currentGuess {
			b.WriteString(line.render(m.cfg.colors))
		} else if i > m.currentGuess {
			b.WriteString(line.renderEmpty())
		} else {
			b.WriteString(line.render(m.cfg.colors))
		}
		b.WriteRune('\n')
	}
	if m.cfg.gameState == StateLoss {
		b.WriteString(renderTargetWord(m.cfg.targetWord))
	}
	b.WriteString("\n\n")
	keys := getKeyLayout()
	for _, ch := range keys {
		StyleChar(&b, ch, m.cfg.colors[m.cfg.alphaState.Get(ch)])
		switch ch {
		case 'p':
			b.WriteRune('\n')
			b.WriteRune(' ')
		case 'l':
			b.WriteRune('\n')
			b.WriteString("  ")
		default:
			b.WriteRune(' ')
		}
	}
	switch m.cfg.gameState {
	case StatePlaying:
		b.WriteString(cFaint.String("\n\nesc: quit.\n"))
	case StateLoss:
		b.WriteString(cFaint.String("\n\nOut of guesses -> enter: play again or esc: quit.\n"))
	case StateWin:
		b.WriteString(cFaint.String("\n\nYou win! -> enter: play again or esc: quit.\n"))
	}
	return tea.NewView(b.String())
}
