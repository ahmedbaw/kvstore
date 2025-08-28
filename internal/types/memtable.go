package types

import "time"

type Memtable struct {
	data      *skipList
	createdAt time.Time
}

func NewMemtable() *Memtable {
	Skiplist := newSkipList()
	createdAt := time.Now()
	return &Memtable{
		data:      Skiplist,
		createdAt: createdAt,
	}
}
