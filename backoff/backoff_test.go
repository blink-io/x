package backoff

import (
	"context"
	"testing"

	"github.com/cenkalti/backoff/v7"
)

func TestBackOff_1(t *testing.T) {
	// An operation that may fail.
	operation := func() (any, error) {
		t.Log("Run operation")
		return nil, nil // or an error
	}

	_, err := backoff.Retry(context.Background(), operation, backoff.WithBackOff(backoff.NewExponentialBackOff()))
	if err != nil {
		// Handle error.
		return
	}

	// Operation is successful.
}
