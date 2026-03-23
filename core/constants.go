package core

var (
	BodyLimit uint = 1 * 1024 * 1014 // 1MB
	LimitMax  uint = 1000000
)

func RateLimit() float64 {
	if Debug {
		return 100.0
	} else {
		return 10.0
	}
}
