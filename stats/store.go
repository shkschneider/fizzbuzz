package stats

import (
	"fizzbuzz/core"
)

type Store interface {
	Put(uri string) // fire-and-forget
	Get() (uint, string) // can be empty
}

func NewStore() Store {
	if db, err := NewSqlite("fizzbuzz.db") ; err != nil {
		core.Logger.Error(err.Error())
		return NewMemory()
	} else {
		return db
	}
}
