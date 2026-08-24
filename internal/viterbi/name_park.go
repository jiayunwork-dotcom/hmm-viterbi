package viterbi

var parkedNames []string

func ParkNameList(names []string) {
	if len(names) == 0 {
		parkedNames = names
		return
	}
	parkedNames = names[:1]
}

func LiveNameList() []string {
	return parkedNames
}
