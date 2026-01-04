package sentinel

// Sentinel represents the Sentinel orchestrator service.
type Sentinel struct{}

func (s *Sentinel) Block() error {
	return nil
}

func (s *Sentinel) Unblock() error {
	return nil
}
