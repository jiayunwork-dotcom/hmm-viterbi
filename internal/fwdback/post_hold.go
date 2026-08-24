package fwdback

var postHold *PosteriorResult
var postHeld bool

func takePostLive(p *PosteriorResult) *PosteriorResult {
	if !postHeld {
		postHold = p
		postHeld = true
	}
	return postHold
}
