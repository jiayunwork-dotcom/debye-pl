package plasma

import "context"

var liveOmegaP = 2.8e8

func abortFreqContext() error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
