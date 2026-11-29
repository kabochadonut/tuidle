package main

import (
	"github.com/kabochadonut/coloric"
)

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
