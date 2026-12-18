package player

import "context"

var _ Backend = (*Player)(nil)

func NewBackend(ctx context.Context) (Backend, error) {
	p, err := NewPlayer(ctx)
	if err != nil {
		return nil, err
	}
	return p, nil
}
