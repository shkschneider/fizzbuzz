package core

func Limit() float64 {
	if Debug {
		return 100.0
	} else {
		return 10.0
	}
}
