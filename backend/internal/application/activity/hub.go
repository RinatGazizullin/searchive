package activity

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type RealtimeEvent struct {
	Type          string    `json:"type"`
	Action        string    `json:"action"`
	ProjectID     *int64    `json:"project_id,omitempty"`
	FileID        *int64    `json:"file_id,omitempty"`
	UserID        *int64    `json:"user_id,omitempty"`
	TargetUserIDs []int64   `json:"target_user_ids,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}

type RealtimePublisher interface {
	Publish(event RealtimeEvent)
}

type subscriber struct {
	actor shared.Actor
	ch    chan RealtimeEvent
}

type Hub struct {
	access        application.AccessChecker
	dispatchDelay time.Duration

	mu   sync.RWMutex
	subs map[*subscriber]struct{}
}

var _ RealtimePublisher = (*Hub)(nil)

func NewHub(access application.AccessChecker) *Hub {
	return &Hub{
		access: access,
		subs:   make(map[*subscriber]struct{}),
	}
}

func (h *Hub) WithDispatchDelay(d time.Duration) *Hub {
	h.dispatchDelay = d
	return h
}

func (h *Hub) Subscribe(actor shared.Actor) (<-chan RealtimeEvent, func()) {
	sub := &subscriber{
		actor: actor,
		ch:    make(chan RealtimeEvent, 32),
	}
	h.mu.Lock()
	h.subs[sub] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs, sub)
			h.mu.Unlock()
		})
	}
	return sub.ch, unsubscribe
}

func (h *Hub) Publish(event RealtimeEvent) {
	if h == nil || strings.TrimSpace(event.Action) == "" {
		return
	}
	if event.Type == "" {
		event.Type = "event"
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	h.mu.RLock()
	if len(h.subs) == 0 {
		h.mu.RUnlock()
		return
	}
	snapshot := make([]*subscriber, 0, len(h.subs))
	for sub := range h.subs {
		snapshot = append(snapshot, sub)
	}
	h.mu.RUnlock()

	go h.dispatch(event, snapshot)
}

func (h *Hub) dispatch(event RealtimeEvent, subs []*subscriber) {
	if h.dispatchDelay > 0 {
		time.Sleep(h.dispatchDelay)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	accessCache := make(map[int64]bool, len(subs))
	for _, sub := range subs {
		if !h.canReceive(ctx, sub.actor, event, accessCache) {
			continue
		}
		select {
		case sub.ch <- event:
		default:
		}
	}
}

func (h *Hub) canReceive(ctx context.Context, actor shared.Actor, event RealtimeEvent, cache map[int64]bool) bool {
	if !actor.Authenticated {
		return false
	}
	for _, targetID := range event.TargetUserIDs {
		if targetID == actor.UserID {
			return true
		}
	}
	if event.UserID != nil && *event.UserID == actor.UserID {
		return true
	}
	if (strings.HasPrefix(event.Action, "abuse_report.") || strings.HasPrefix(event.Action, "moderation.")) &&
		(actor.SystemRole == shared.SystemRoleModerator || actor.SystemRole == shared.SystemRoleAdmin) {
		return true
	}
	if strings.HasPrefix(event.Action, "admin.") && actor.SystemRole == shared.SystemRoleAdmin {
		return true
	}
	if h.access == nil || (event.ProjectID == nil && event.FileID == nil) {
		return false
	}

	if allowed, ok := cache[actor.UserID]; ok {
		return allowed
	}

	var allowed bool
	if event.FileID != nil {
		if _, err := h.access.RequireNodeRole(ctx, actor, *event.FileID, shared.RoleViewer); err == nil {
			allowed = true
		}
	}
	if !allowed && event.ProjectID != nil {
		if _, err := h.access.RequireProjectRole(ctx, actor, *event.ProjectID, shared.RoleViewer); err == nil {
			allowed = true
		}
	}
	cache[actor.UserID] = allowed
	return allowed
}
