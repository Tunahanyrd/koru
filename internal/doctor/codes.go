package doctor

// IssueCode represents a unique type-safe diagnostic error/warning identifier.
type IssueCode string

const (
	// Database and Reference Errors
	CodeOrphanDocument IssueCode = "ORPHAN_DOCUMENT" // Document points to non-existent blob ID

	// Active Blobs Storage Errors
	CodeMissingBlobFile  IssueCode = "MISSING_BLOB_FILE"  // Physical blob file missing from disk
	CodeBlobSizeMismatch IssueCode = "BLOB_SIZE_MISMATCH" // File size doesn't match DB stored_size
	CodeBlobHashMismatch IssueCode = "BLOB_HASH_MISMATCH" // SHA256 mismatch against stored_sha256

	// Derived Blobs (OCR cached text) Errors
	CodeMissingDerivedFile  IssueCode = "MISSING_DERIVED_FILE"  // Derived file is missing from disk
	CodeDerivedSizeMismatch IssueCode = "DERIVED_SIZE_MISMATCH" // Derived file size mismatch
	CodeDerivedHashMismatch IssueCode = "DERIVED_HASH_MISMATCH" // Derived file SHA256 mismatch

	// Disk Orphan Files (Unreferenced by Database)
	CodeOrphanBlobFile    IssueCode = "ORPHAN_BLOB_FILE"    // Unreferenced blob file older than 24h
	CodeOrphanDerivedFile IssueCode = "ORPHAN_DERIVED_FILE" // Unreferenced derived file older than 24h

	// Background Job Pipeline Warnings
	CodeStuckJob IssueCode = "STUCK_JOB" // Active job running for more than 30 minutes
)
