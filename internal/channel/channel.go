package channel

import "context"

// Handler is the only bridge a platform adapter needs into the agent.
type Handler func(ctx context.Context, sessionID, text string) (string, error)

type Channel interface {
	Name() string
	Start(ctx context.Context) error
}
