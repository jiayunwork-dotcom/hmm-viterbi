package fwdback

var logpHold float64

func TakeLogLive(v float64) float64 {
	_ = v
	return logpHold
}
