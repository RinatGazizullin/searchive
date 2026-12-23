package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	appactivity "github.com/RinatGazizullin/searchive/backend/internal/application/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type wsTestAuth struct {
	actors map[string]shared.Actor
}

func (a wsTestAuth) AuthenticateSession(_ context.Context, rawToken string) (shared.Actor, error) {
	if actor, ok := a.actors[rawToken]; ok {
		return actor, nil
	}
	return shared.Actor{}, shared.ErrUnauthorized
}

type wsTestAccess struct {
	allowedProjects map[int64]map[int64]bool
}

func (a wsTestAccess) RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error {
	for _, r := range allowed {
		if actor.SystemRole == r {
			return nil
		}
	}
	return shared.ErrForbidden
}

func (a wsTestAccess) EffectiveProjectRole(ctx context.Context, actor shared.Actor, projectID int64) (shared.Role, error) {
	return a.RequireProjectRole(ctx, actor, projectID, shared.RoleViewer)
}

func (a wsTestAccess) EffectiveNodeRole(ctx context.Context, actor shared.Actor, nodeID int64) (shared.Role, error) {
	return a.RequireNodeRole(ctx, actor, nodeID, shared.RoleViewer)
}

func (a wsTestAccess) RequireProjectRole(_ context.Context, actor shared.Actor, projectID int64, _ shared.Role) (shared.Role, error) {
	if a.allowedProjects[projectID][actor.UserID] {
		return shared.RoleViewer, nil
	}
	return "", shared.ErrForbidden
}

func (a wsTestAccess) RequireNodeRole(_ context.Context, _ shared.Actor, _ int64, _ shared.Role) (shared.Role, error) {
	return "", shared.ErrForbidden
}

func TestWSHandler_AuthPingAndAuthorizedEventDelivery(t *testing.T) {
	access := wsTestAccess{
		allowedProjects: map[int64]map[int64]bool{
			10: {1: true},
		},
	}
	hub := appactivity.NewHub(access)
	auth := wsTestAuth{
		actors: map[string]shared.Actor{
			"tok-1": {UserID: 1, Username: "alice", SystemRole: shared.SystemRoleUser, Authenticated: true},
			"tok-2": {UserID: 2, Username: "bob", SystemRole: shared.SystemRoleUser, Authenticated: true},
		},
	}

	router := httptransport.NewRouter(httptransport.RouterDeps{
		SessionAuth: auth,
		WS:          httptransport.NewWSHandler(hub),
	})
	srv := httptest.NewServer(router)
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/ws"

	_, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated WS, got err=%v resp=%v", err, resp)
	}

	conn1, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": []string{"Bearer tok-1"}})
	if err != nil {
		t.Fatalf("dial ws user 1 failed: %v", err)
	}
	defer func() { _ = conn1.Close() }()

	conn2, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": []string{"Bearer tok-2"}})
	if err != nil {
		t.Fatalf("dial ws user 2 failed: %v", err)
	}
	defer func() { _ = conn2.Close() }()

	if err := conn1.WriteJSON(map[string]string{"type": "ping"}); err != nil {
		t.Fatalf("write ping failed: %v", err)
	}
	_ = conn1.SetReadDeadline(time.Now().Add(2 * time.Second))
	var pong map[string]string
	if err := conn1.ReadJSON(&pong); err != nil || pong["type"] != "pong" {
		t.Fatalf("expected pong, got %v err=%v", pong, err)
	}

	projID := int64(10)
	fileID := int64(99)
	hub.Publish(appactivity.RealtimeEvent{
		Type:      "event",
		Action:    "file.processed",
		ProjectID: &projID,
		FileID:    &fileID,
	})

	_ = conn1.SetReadDeadline(time.Now().Add(2 * time.Second))
	var ev appactivity.RealtimeEvent
	if err := conn1.ReadJSON(&ev); err != nil {
		t.Fatalf("expected user 1 to receive event: %v", err)
	}
	if ev.Action != "file.processed" || ev.ProjectID == nil || *ev.ProjectID != 10 || ev.FileID == nil || *ev.FileID != 99 {
		t.Fatalf("unexpected ws event payload: %+v", ev)
	}

	_ = conn2.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
	var leaked appactivity.RealtimeEvent
	if err := conn2.ReadJSON(&leaked); err == nil {
		t.Fatalf("unauthorized user 2 must not receive private project event, got %+v", leaked)
	}
}
