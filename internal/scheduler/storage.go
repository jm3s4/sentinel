package scheduler

import "context"

// Store defines the interface for persisting schedules.
type Store interface {
	// Create saves a new schedule
	Create(ctx context.Context, schedule *Schedule) error

	// Get retrieves a schedule by ID
	Get(ctx context.Context, id string) (*Schedule, error)

	// Update modifies an existing schedule
	Update(ctx context.Context, schedule *Schedule) error

	// Delete removes a schedule by ID
	Delete(ctx context.Context, id string) error

	// List returns all schedules
	List(ctx context.Context) ([]*Schedule, error)

	// ListEnabled returns only enabled schedules
	ListEnabled(ctx context.Context) ([]*Schedule, error)
}
