package yk_event

import (
	"testing"
)

type user struct {
	Manager *Manager
}

func BenchmarkUserEventTrigger(b *testing.B) {
	// buf := new(bytes.Buffer)
	users := make([]user, 0, b.N)
	for i := 0; i < b.N; i++ {
		user := user{Manager: NewManager()}
		l1 :=
			func(e map[string]any) {
				return
			}
		l2 := func(e map[string]any) {
			return
		}
		user.Manager.On("event1", l1, false)
		user.Manager.On("event1", l2, false)
		users = append(users, user)

	}

	for i := 0; i < b.N; i++ {
		users[i].Manager.Trigger("event1", map[string]any{"id": i})
	}
}

func BenchmarkUserEventAsyncTrigger(b *testing.B) {
	users := make([]user, 0, b.N)
	for i := 0; i < b.N; i++ {
		user := user{Manager: NewManager()}
		l1 := func(e map[string]any) {
			return
		}
		l2 := func(e map[string]any) {
			return
		}
		user.Manager.On("event1", l1, false)
		user.Manager.On("event2", l2, false)
		// user.Manager.AddEvent(event.NewBasic("event1", nil))
		users = append(users, user)
	}

	for i := 0; i < b.N; i++ {
		users[i].Manager.AsyncTrigger("event1", map[string]any{"id": i})
	}
}
