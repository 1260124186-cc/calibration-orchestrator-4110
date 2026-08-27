package service

import (
	"fmt"
	"sync/atomic"
)

type IDGenerator struct{ sequence atomic.Uint64 }

func NewIDGenerator(start uint64) *IDGenerator {
	g := &IDGenerator{}
	g.sequence.Store(start)
	return g
}

func (g *IDGenerator) Next(prefix string) string {
	return fmt.Sprintf("%s-%03d", prefix, g.sequence.Add(1))
}
