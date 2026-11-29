package main

import (
	"bytes"
	_ "embed"
	"github.com/kabochadonut/coloric"
	"math/rand/v2"
	"strings"
)

const (
	StateUnknown uint8 = iota
	StateAbsent
	StatePresent
	StateCorrect
)

// Alphabet - key states
type AlphabetState uint64

func (a *AlphabetState) Set(char byte, state uint8) {
	if char < 'a' || char > 'z' {
		return
	}
	// Each letter takes 2 bits, so multiply index by 2
	shift := uint(char-'a') * 2

	// 1. Clear the 2 bits at the target position using a mask (0b11 = 3)
	*a &^= (3 << shift)

	// 2. Set the new state (masked with 3 to ensure it's only 2 bits)
	*a |= AlphabetState(state&3) << shift
}

// Get retrieves the state for a lowercase letter ('a'-'z')
func (a AlphabetState) Get(char byte) uint8 {
	if char < 'a' || char > 'z' {
		return 0
	}
	shift := uint(char-'a') * 2

	// Shift the target bits to the rightmost position and mask with 3 (0b11)
	return uint8((a >> shift) & 3)
}

// Embeds
//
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

// Line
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

func (l line) render(c []*coloric.Color) string {
	var b strings.Builder
	for i, ch := range l.chars {
		StyleChar(&b, ch, c[l.states[i]])
	}
	return b.String()
}

// Style - color
func StyleChar(b *strings.Builder, c byte, color *coloric.Color) {
	b.WriteString(color.SetFormat())
	b.WriteRune(' ')
	b.WriteByte(c)
	b.WriteRune(' ')
	b.WriteString(color.UnsetFormat())
}

// Helper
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
