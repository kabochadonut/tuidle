package main

import (
	"bytes"
	tea "charm.land/bubbletea/v2"
	_ "embed"
	"fmt"
	"github.com/kabochadonut/coloric"
	"math/rand/v2"
	"os"
	"strings"
)

//go:embed allowed.txt
var allowedTxt []byte

//go:embed answers.txt
var answersTxt string

func getAnswers() []string {
	cleaned := strings.ReplaceAll(strings.TrimSpace(answersTxt), "\r\n", "\n")
	if cleaned != "" {
		return strings.Split(cleaned, "\n")
	}
	return []string{"terds"}
}

func validGuess(target []byte) bool {
	for line := range bytes.SplitSeq(allowedTxt, []byte("\n")) {
		line = bytes.TrimSuffix(line, []byte("\r"))
		if bytes.Equal(line, target) {
			return true
		}
	}
	return false
}

func getRandomWord(words []string) string {
	if len(words) == 0 {
		return ""
	}
	return words[rand.IntN(len(words))]
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

type line struct {
	chars   []byte
	states  []uint8
	current int
}

type board struct {
	lines []line
}
type GameState uint8

const (
	StatePlaying = iota
	StateWin
	StateLoss
)

type config struct {
	gameState  GameState
	alphaState AlphabetState
	colors     []*coloric.Color
	targetWord string
}

type model struct {
	cfg          config
	board        board
	currentGuess int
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
			b.WriteString(line.renderPrevious(m.cfg.colors))
		} else if i > m.currentGuess {
			b.WriteString(line.renderEmpty())
		} else {
			b.WriteString(line.renderPrevious(m.cfg.colors))
		}
		b.WriteRune('\n')
	}
	if m.cfg.gameState == StateLoss {
		b.WriteString(renderTargetWord(m.cfg.targetWord))
	}
	b.WriteRune('\n')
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
		b.WriteString(cFaint.String("\n\nOut of guesses - enter: play again or esc: quit.\n"))
	case StateWin:
		b.WriteString(cFaint.String("\n\nYou win! -> enter: play again or esc: quit.\n"))
	}
	return tea.NewView(b.String())
}

func (l *line) submit(word []byte, a *AlphabetState) bool {
	runeCountMap := make(map[byte]int, len(word))
	stateMap := make(map[byte]uint8, len(word))
	for _, r := range word {
		if _, ok := runeCountMap[r]; !ok {
			runeCountMap[r] = 0
			stateMap[r] = 0
		}
		runeCountMap[r]++
		stateMap[r]++
	}
	for i, ru := range l.chars {
		if _, ok := runeCountMap[ru]; ok {
			if l.chars[i] == word[i] {
				l.states[i] = StateCorrect
				a.Set(l.chars[i], StateCorrect)
				runeCountMap[ru]--
				if runeCountMap[ru] == 0 {
					delete(runeCountMap, ru)
				}
			}
		}
	}
	for i, ru := range l.chars {
		if l.states[i] == StateCorrect {
			continue
		}
		if _, ok := runeCountMap[ru]; ok {
			if runeCountMap[ru] > 0 {
				l.states[i] = StatePresent
				a.Set(ru, max(StatePresent, a.Get(ru)))
				runeCountMap[ru]--
				if runeCountMap[ru] == 0 {
					delete(runeCountMap, ru)
				}
			}
		} else {
			a.Set(ru, StateAbsent)
		}
	}
	completeMatch := true
	for i := range l.states {
		if l.states[i] != StateCorrect {
			completeMatch = false
			break
		}
	}
	return completeMatch
}

func StyleChar(b *strings.Builder, c byte, color *coloric.Color) {
	b.WriteString(color.SetFormat())
	b.WriteRune(' ')
	b.WriteByte(c)
	b.WriteRune(' ')
	b.WriteString(color.UnsetFormat())
}

func (l line) render() string {
	var b strings.Builder
	for _, ch := range l.chars {
		StyleChar(&b, ch, cUnknown)
	}
	return b.String()
}

func renderTargetWord(word string) string {
	var b strings.Builder
	for _, ch := range word {
		StyleChar(&b, byte(ch), cReveal)
	}
	return b.String()
}

func (l line) renderEmpty() string {
	var b strings.Builder
	for range l.chars {
		StyleChar(&b, ' ', cAbsent)
	}
	return b.String()
}

func (l line) renderPrevious(c []*coloric.Color) string {
	var b strings.Builder
	for i, ch := range l.chars {
		StyleChar(&b, ch, c[l.states[i]])
	}
	return b.String()
}

func getKeyLayout() []byte {
	return []byte{
		'q',
		'w',
		'e',
		'r',
		't',
		'y',
		'u',
		'i',
		'o',
		'p',
		'a',
		's',
		'd',
		'f',
		'g',
		'h',
		'j',
		'k',
		'l',
		'z',
		'x',
		'c',
		'v',
		'b',
		'n',
		'm',
	}
}
