package main

import (
	"github.com/kabochadonut/coloric"
)

var cCorrect = coloric.New(coloric.Bold, coloric.FgGreen, coloric.Reverse)
var cPresent = coloric.New(coloric.Bold, coloric.FgYellow, coloric.Reverse)
var cAbsent = coloric.New(coloric.Bold, coloric.Reverse).Fg(240).Bg(7)
var cUnknown = coloric.New(coloric.Bold, coloric.Reverse)
var cReveal = coloric.New(coloric.Bold, coloric.FgRed, coloric.Reverse)
var cFaint = coloric.New(coloric.Faint)
