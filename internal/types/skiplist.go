package types

import "time"

const maxAge = 4 * time.Hour
const maxLevel = 10
const maxSize = 10
const probability = 0.5

type Node struct {
	key     string
	value   []byte
	forward []*Node
}

type skipList struct {
	header    []*Node // Header node contains pointers to the first node at each level
	sentinel  Node    // Node at the end of the list with a key value greater than any other value
	levels    int
	size      int
	maxSize   int
	maxAge    time.Duration
	lastFlush time.Time
}

func newSkipList() *skipList {
	header := make([]*Node, maxLevel)
	return &skipList{
		header: header,
		sentinel: Node{
			key: "~~~~~~~Infinity~~~~~~",
		},
		levels:  0,
		size:    0,
		maxSize: maxSize,
		maxAge:  maxAge,
	}
}
