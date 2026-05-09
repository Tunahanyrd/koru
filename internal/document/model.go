package document

import "time"

type Tag struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

type DocumentTag struct {
	DocumentID int64
	TagID      int64
}

type Folder struct {
	ID        int64
	ParentID  *int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Status string

const (
	StatusImported   Status = "imported"
	StatusProcessing Status = "processing"
	StatusReady      Status = "ready"
	StatusFailed     Status = "failed"
	StatusCorrupt    Status = "corrupt"
)

type Document struct {
	ID     int64
	BlobID int64

	Title            string
	OriginalFilename string
	DisplayName      string
	Extension        string
	MimeType         string

	FolderID *int64
	Status   Status

	CreatedAt  time.Time
	UpdatedAt  time.Time
	ImportedAt time.Time
	DeletedAt  *time.Time
}

type DerivedKind string

const (
	DerivedOCRText   DerivedKind = "ocr_text"
	DerivedThumbnail DerivedKind = "thumbnail"
	DerivedPreview   DerivedKind = "preview"
)

type DerivedBlob struct {
	ID           int64
	DocumentID   int64
	Kind         DerivedKind
	RelativePath string
	SHA256       string
	Size         int64
	MimeType     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
