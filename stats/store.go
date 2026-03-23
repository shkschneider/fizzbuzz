package stats

type Store interface {
	Put(uri string) // fire-and-forget
	Get() (uint, string) // can be empty
}
