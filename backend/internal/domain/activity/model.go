package activity

import (
	"encoding/json"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type Event struct {
	ID            int64
	ProjectID     *int64
	ProjectName   *string
	FileID        *int64
	FileName      *string
	NodeType      *string
	UserID        *int64
	ActorUsername *string
	TargetUserIDs []int64
	Action        string
	Details       json.RawMessage
	CreatedAt     time.Time
}

type RecordParams struct {
	ProjectID     *int64
	FileID        *int64
	UserID        *int64
	TargetUserIDs []int64
	Action        string
	Details       json.RawMessage
}

type SyncFeed struct {
	Events      []Event
	UnreadCount int
	ServerTime  time.Time
}

type GlobalFilter struct {
	Action    *string
	UserID    *int64
	ProjectID *int64
	FromTime  *time.Time
	ToTime    *time.Time
	Page      shared.Page
}

type AdminLoginAudit struct {
	ID            int64
	UserID        *int64
	ActorUsername *string
	Details       json.RawMessage
	CreatedAt     time.Time
}
