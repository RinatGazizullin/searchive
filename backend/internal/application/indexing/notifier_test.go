package indexing_test

import (
	"sync"
	"testing"
	"time"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
)

func TestNotifierBroadcastAndUnsubscribe(t *testing.T) {
	notifier := appindexing.NewNotifier()

	ch1, unsub1 := notifier.Subscribe()
	ch2, unsub2 := notifier.Subscribe()
	defer unsub2()

	notifier.Notify()
	notifier.Notify()

	select {
	case <-ch1:
	case <-time.After(time.Second):
		t.Fatal("subscriber 1 did not receive notification")
	}

	select {
	case <-ch2:
	case <-time.After(time.Second):
		t.Fatal("subscriber 2 did not receive notification")
	}

	unsub1()
	unsub1()

	notifier.Notify()

	select {
	case <-ch1:
		t.Fatal("unsubscribed subscriber 1 must not receive notification")
	default:
	}

	select {
	case <-ch2:
	case <-time.After(time.Second):
		t.Fatal("subscriber 2 did not receive second notification")
	}
}

func TestNotifierConcurrentStress(t *testing.T) {
	notifier := appindexing.NewNotifier()
	var wg sync.WaitGroup

	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				ch, unsub := notifier.Subscribe()
				notifier.Notify()
				select {
				case <-ch:
				default:
				}
				unsub()
			}
		}()
	}

	wg.Wait()
}
