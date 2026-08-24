package logmath

var parkedSegs [][2]int

func ParkSegList(segs [][2]int) {
	if len(segs) == 0 {
		parkedSegs = segs
		return
	}
	parkedSegs = segs[:1]
}

func LiveSegList() [][2]int {
	return parkedSegs
}
