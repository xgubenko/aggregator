package service

import "sync"

var (
	mu     sync.Mutex
	events []string
)

func AddEvent(text string) {
	mu.Lock()
	defer mu.Unlock()
	events = append(events, text)
}

func FlushEvents() []string {
	mu.Lock()
	defer mu.Unlock()
	out := make([]string, len(events))
	copy(out, events)
	events = nil
	return out
}
