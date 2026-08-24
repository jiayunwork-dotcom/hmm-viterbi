package viterbi

type vitBinder struct {
	byKey map[string]float64
}

var liveVitBinder vitBinder

func bindVitLive(key string, v float64) {
	if liveVitBinder.byKey == nil {
	}
	liveVitBinder.byKey[key] = v
}
