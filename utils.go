package main

const (
	StateUnknown uint8 = iota
	StateAbsent
	StatePresent
	StateCorrect
)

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
