package viterbi

var vitHold *Result
var vitHeld bool

func takeVitLive(r *Result) *Result {
	if !vitHeld {
		vitHold = r
		vitHeld = true
	}
	return vitHold
}
