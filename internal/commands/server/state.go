// Purpose: Define request admission and conversation ownership under the service's existing mutex.
// Pattern: Plain feature-owned state aggregates.
// Usage: Service use cases mutate these registries while lifecycle operations release their resources.
// Related: internal/commands/server/service.go, internal/commands/server/tasks.go, internal/commands/server/lifecycle.go.
package server

type requestRegistry struct {
	active     map[string]*request
	bySession  map[string]*request
	admissions chan struct{}
	last       *Task
	admitting  string
}

type conversationRegistry struct {
	conversation *Conversation
	jobs         map[string]*Conversation
	retiring     map[string]chan struct{}
}
