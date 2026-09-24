package publish

import (
	"encoding/json"

	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
)

// FileActionKind discriminates between the FileAction variants. Mirrors the
// Scala sealed trait `FileAction` (CopyAction / KeepAction / DeleteAction).
type FileActionKind int

const (
	ActionCopy FileActionKind = iota
	ActionKeep
	ActionDelete
)

// FileAction is the union of copy, keep, and delete actions produced by
// ComputeFileActions. The receiver is dispatched by `Kind`.
type FileAction struct {
	Kind FileActionKind

	// Common fields used by Copy and Keep.
	Pkg        *Package
	File       *SourceFile
	BaseKey    string
	FileKey    string
	PackageKey string

	// Copy and Keep destination bucket; Delete uses FromBucket.
	ToBucket    string
	FromBucket  string
	S3VersionID *string
	SHA256      *string
}

// CopyToKey is the destination object key for a Copy action.
func (a *FileAction) CopyToKey() string {
	return utils.JoinKeys(a.BaseKey, a.FileKey)
}

// DeleteFromKey is the object key targeted by a Delete action.
func (a *FileAction) DeleteFromKey() string {
	return utils.JoinKeys(a.BaseKey, a.FileKey)
}

// ----------------------------------------------------------------------------
// FileActionList — the JSON written to file-actions.json (used by the cleanup
// lambda on failure).
// ----------------------------------------------------------------------------

// FileActionType is the JSON tag used inside FileActionItem. Matches the
// Scala enumeratum Camelcase encoding: CopyFile / KeepFile / DeleteFile.
type FileActionType string

const (
	FileActionCopy   FileActionType = "CopyFile"
	FileActionKeep   FileActionType = "KeepFile"
	FileActionDelete FileActionType = "DeleteFile"
)

// FileActionItem is a JSON-serializable record describing a single file
// action.
type FileActionItem struct {
	Action    FileActionType `json:"action"`
	Bucket    string         `json:"bucket"`
	Path      string         `json:"path"`
	VersionID *string        `json:"versionId,omitempty"`
}

// FileActionList wraps a list of FileActionItem.
type FileActionList struct {
	FileActionList []FileActionItem `json:"fileActionList"`
}

// FileActionListFrom builds a FileActionList from a slice of FileAction. Path
// uses the same join rule as the Scala FileActionList.path: a single '/'
// between baseKey and fileKey.
func FileActionListFrom(actions []FileAction) FileActionList {
	out := FileActionList{FileActionList: make([]FileActionItem, 0, len(actions))}
	for _, a := range actions {
		var item FileActionItem
		switch a.Kind {
		case ActionCopy:
			item = FileActionItem{
				Action:    FileActionCopy,
				Bucket:    a.ToBucket,
				Path:      utils.JoinKeys(a.BaseKey, a.FileKey),
				VersionID: a.S3VersionID,
			}
		case ActionKeep:
			item = FileActionItem{
				Action:    FileActionKeep,
				Bucket:    a.ToBucket,
				Path:      utils.JoinKeys(a.BaseKey, a.FileKey),
				VersionID: a.S3VersionID,
			}
		case ActionDelete:
			item = FileActionItem{
				Action:    FileActionDelete,
				Bucket:    a.FromBucket,
				Path:      utils.JoinKeys(a.BaseKey, a.FileKey),
				VersionID: a.S3VersionID,
			}
		}
		out.FileActionList = append(out.FileActionList, item)
	}
	return out
}

// ToJSON marshals the action list with Scala's drop-null + 2-space-indent
// behavior. Used by Storage.uploadToS3 for file-actions.json.
func (l FileActionList) ToJSON() ([]byte, error) {
	return json.MarshalIndent(l, "", "  ")
}
