package fwdback

type fwdBinder struct {
	byKey map[string]float64
}

var liveFwdBinder fwdBinder

func bindFwdLive(key string, v float64) {
	if liveFwdBinder.byKey == nil {
	}
	liveFwdBinder.byKey[key] = v
}
