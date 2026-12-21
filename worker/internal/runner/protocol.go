package runner

import "context"

type Request struct {
	InputPath       string `json:"input_path"`
	FileKind        string `json:"file_kind"`
	MimeType        string `json:"mime_type"`
	FileName        string `json:"file_name,omitempty"`
	PreviewOutPath  string `json:"preview_out_path,omitempty"`
	FullTextOutPath string `json:"full_text_out_path,omitempty"`
}

type Exif struct {
	TakenAt     *string  `json:"taken_at,omitempty"`
	CameraModel *string  `json:"camera_model,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
}

type Response struct {
	SHA256          string   `json:"sha256"`
	ActualSize      int64    `json:"actual_size"`
	PreviewCreated  bool     `json:"preview_created"`
	FullTextCreated bool     `json:"full_text_created"`
	SnippetText     string   `json:"snippet_text"`
	AutoTags        []string `json:"auto_tags"`
	Exif            Exif     `json:"exif"`
	Warnings        []string `json:"warnings"`
	Error           string   `json:"error"`
}

type Processor interface {
	Process(ctx context.Context, req Request) (Response, error)
	Close() error
}
