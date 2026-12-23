package storage

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type NodeType string

const (
	NodeTypeFolder NodeType = "folder"
	NodeTypeFile   NodeType = "file"
)

func (t NodeType) Valid() bool {
	return t == NodeTypeFolder || t == NodeTypeFile
}

type FileKind string

const (
	FileKindDocument FileKind = "document"
	FileKindImage    FileKind = "image"
	FileKindOther    FileKind = "other"
)

func (k FileKind) Valid() bool {
	return k == FileKindDocument || k == FileKindImage || k == FileKindOther
}

func DetectFileKind(fileName, mimeType string) FileKind {
	mt := strings.ToLower(strings.TrimSpace(mimeType))
	if idx := strings.IndexByte(mt, ';'); idx >= 0 {
		mt = strings.TrimSpace(mt[:idx])
	}

	if strings.HasPrefix(mt, "image/") {
		return FileKindImage
	}

	switch mt {
	case "application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.oasis.opendocument.text",
		"application/rtf",
		"text/plain",
		"text/markdown",
		"text/csv":
		return FileKindDocument
	}

	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(fileName)))
	switch ext {
	case ".jpg", ".jpeg", ".jpe", ".jfif", ".png", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".jp2", ".heic", ".heif", ".svg":
		return FileKindImage
	case ".pdf", ".doc", ".docx", ".odt", ".rtf", ".txt", ".md", ".csv":
		return FileKindDocument
	default:
		return FileKindOther
	}
}

const (
	maxNodeNameLength = 255
	maxUserTagLength  = 100
)

func ValidateNodeName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return &shared.ValidationError{Field: "name", Message: "must not be empty"}
	}
	if len(name) > maxNodeNameLength {
		return &shared.ValidationError{Field: "name", Message: "exceeds maximum length of 255 characters"}
	}
	if strings.ContainsAny(name, "/\\") {
		return &shared.ValidationError{Field: "name", Message: "must not contain path separators"}
	}
	if name == "." || name == ".." {
		return &shared.ValidationError{Field: "name", Message: "must not be '.' or '..'"}
	}
	return nil
}

func ValidateTag(tag string) (string, error) {
	trimmed := strings.TrimSpace(tag)
	if trimmed == "" {
		return "", &shared.ValidationError{Field: "tag", Message: "must not be empty"}
	}
	if len(trimmed) > maxUserTagLength {
		return "", &shared.ValidationError{Field: "tag", Message: "exceeds maximum length of 100 characters"}
	}
	return trimmed, nil
}

type FileNode struct {
	ID               int64
	ProjectID        int64
	Name             string
	NodeType         NodeType
	FileKind         *FileKind
	MimeType         *string
	CreatedBy        *int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	TrashedAt        *time.Time
	ParentID         *int64
	Size             *int64
	ActiveLock       *FileLock
	ProcessingStatus *JobStatus
}

func (n FileNode) IsTrashed() bool {
	return n.TrashedAt != nil
}

type UserTag struct {
	NodeID    int64
	Tag       string
	CreatedBy *int64
	CreatedAt time.Time
}

type ProjectInfo struct {
	ID      int64
	OwnerID int64
	Name    string
}

type NodeDetails struct {
	Node             FileNode
	Path             string
	EffectiveRole    shared.Role
	UserTags         []UserTag
	ActiveLock       *FileLock
	LatestSnapshot   *Snapshot
	Content          *FileContent
	ProcessingStatus *JobStatus
}
