package testhelper

import (
	"testing"
	"time"

	"github.com/artygan/bybit-hirokisan-client/v2"
	resthelper "github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

// SubscribeFunc subscribes a function to a topic.
type SubscribeFunc[T any] func(f func(T) error) (unsubscribe func() error, err error)

// TestTopic compares the structure of the first message of a topic with the golden file. The trigger, if there is one,
// makes Bybit send the message, it is called when the subscription is active.
func TestTopic[T any](t *testing.T, svc bybit.WebsocketExecutor, goldenFilename string, subscribe SubscribeFunc[T], trigger func()) {
	t.Helper()

	if !ReceiveTopic(t, svc, goldenFilename, subscribe, trigger) {
		t.Fatal("no message of the topic")
	}
}

// ReceiveTopic is TestTopic for a topic of rare events: it returns false if there was no message.
func ReceiveTopic[T any](t *testing.T, svc bybit.WebsocketExecutor, goldenFilename string, subscribe SubscribeFunc[T], trigger func()) (received bool) {
	t.Helper()

	_, err := subscribe(func(response T) error {
		if !received {
			resthelper.CompareShape(t, goldenFilename, resthelper.ConvertToJSON(response))
			resthelper.UpdateFile(t, goldenFilename, resthelper.ConvertToJSON(response))
		}

		received = true

		return nil
	})
	require.NoError(t, err)

	if trigger != nil {
		// The answers to the auth and to the subscription.
		for range 2 {
			require.NoError(t, svc.Run())
		}

		trigger()
	}

	// Run waits for a message without a limit, closing the connection ends it.
	closed := false
	timer := time.AfterFunc(15*time.Second, func() {
		closed = true
		_ = svc.Close()
	})

	defer timer.Stop()

	for !received {
		if err := svc.Run(); err != nil {
			if closed {
				return false
			}

			require.NoError(t, err)
		}
	}

	return true
}
