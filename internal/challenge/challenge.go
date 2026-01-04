package challenge

import (
	"context"
	"fmt"
)

// Challenge represents a challenge to be completed before unblocking.
type Challenge interface {
	Name() string
	Execute(ctx context.Context) error
}

// Orchestrator orchestrates the execution of challenges.
type Orchestrator struct {
	challenges []Challenge
}

// NewOrchestrator returns a new orchestrator.
func NewOrchestrator(challenges []Challenge) *Orchestrator {
	return &Orchestrator{
		challenges: challenges,
	}
}

// ExecuteAll executes all challenges in the correct order.
func (o *Orchestrator) ExecuteAll(ctx context.Context) error {
	for _, challenge := range o.challenges {
		if err := challenge.Execute(ctx); err != nil {
			return fmt.Errorf("challenge %s failed: %w", challenge.Name(), err)
		}
	}
	return nil
}
