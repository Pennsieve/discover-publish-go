package publish

import (
	"encoding/json"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// FileType is a Pennsieve file type. It is a string enum encoded as the
// case-object name in Scala (e.g. "Markdown", "PNG", "GenericData").
type FileType string

const (
	FileTypePDF                      FileType = "PDF"
	FileTypeMEF                      FileType = "MEF"
	FileTypeEDF                      FileType = "EDF"
	FileTypeBDF                      FileType = "BDF"
	FileTypeTDMS                     FileType = "TDMS"
	FileTypeOpenEphys                FileType = "OpenEphys"
	FileTypePersyst                  FileType = "Persyst"
	FileTypeDICOM                    FileType = "DICOM"
	FileTypeNIFTI                    FileType = "NIFTI"
	FileTypePNG                      FileType = "PNG"
	FileTypeJSON                     FileType = "Json"
	FileTypeCSV                      FileType = "CSV"
	FileTypeTSV                      FileType = "TSV"
	FileTypeText                     FileType = "Text"
	FileTypeXML                      FileType = "XML"
	FileTypeHTML                     FileType = "HTML"
	FileTypeMSExcel                  FileType = "MSExcel"
	FileTypeMSWord                   FileType = "MSWord"
	FileTypeMP4                      FileType = "MP4"
	FileTypeWEBM                     FileType = "WEBM"
	FileTypeOGG                      FileType = "OGG"
	FileTypeMOV                      FileType = "MOV"
	FileTypeMAT                      FileType = "MAT"
	FileTypeJPEG                     FileType = "JPEG"
	FileTypeJPEG2000                 FileType = "JPEG2000"
	FileTypeMatlab                   FileType = "MATLAB"
	FileTypeHDF5                     FileType = "HDF5"
	FileTypeHDF                      FileType = "HDF"
	FileTypeTIFF                     FileType = "TIFF"
	FileTypeOMETIFF                  FileType = "OMETIFF"
	FileTypeBRUKERTIFF               FileType = "BRUKERTIFF"
	FileTypeGIF                      FileType = "GIF"
	FileTypeMarkdown                 FileType = "Markdown"
	FileTypeGenericData              FileType = "GenericData"
	FileTypeAdobeIllustrator         FileType = "AdobeIllustrator"
)

// PublishedContributor matches Scala com.pennsieve.models.PublishedContributor.
// Fields use snake_case, matching Circe's Scala field name (no implicit
// camelCase conversion).
type PublishedContributor struct {
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	Orcid         *string `json:"orcid,omitempty"`
	MiddleInitial *string `json:"middle_initial,omitempty"`
	Degree        *string `json:"degree,omitempty"`
}

// PublishedCollection matches Scala com.pennsieve.models.PublishedCollection.
type PublishedCollection struct {
	Name string `json:"name"`
}

// PublishedExternalPublication matches Scala model. Doi is encoded as a plain
// string. RelationshipType is a string enum.
type PublishedExternalPublication struct {
	Doi              string  `json:"doi"`
	RelationshipType *string `json:"relationshipType,omitempty"`
}

// FileManifest matches com.pennsieve.models.FileManifest. The Scala encoder
// strips `id` from the default encoding (used in manifest.json). For the
// publish.json output, FileManifestIDWrapper re-adds `id`. We model that here
// by keeping `id` on the struct and using a separate wrapper type for
// publish.json so we can opt-in to including `id`.
type FileManifest struct {
	Name            string     `json:"name"`
	Path            string     `json:"path"`
	Size            int64      `json:"size"`
	FileType        FileType   `json:"fileType"`
	SourcePackageID *string    `json:"sourcePackageId,omitempty"`
	ID              *uuid.UUID `json:"-"` // omitted from manifest.json; re-added by FileManifestWithID
	S3VersionID     *string    `json:"s3VersionId,omitempty"`
	SHA256          *string    `json:"sha256,omitempty"`
}

// FileManifestWithID is the encoding form used in publish.json — it includes
// `id` as part of the JSON object, mirroring FileManifestIDWrapper in Scala.
type FileManifestWithID struct {
	FileManifest
}

// MarshalJSON inserts the `id` field after the standard FileManifest fields,
// matching the Scala FileManifestIDWrapper which adds `id` last.
func (w FileManifestWithID) MarshalJSON() ([]byte, error) {
	base, err := json.Marshal(w.FileManifest)
	if err != nil {
		return nil, err
	}
	if w.ID == nil {
		// `id` is Option[UUID]; when absent, Scala drops the field
		// (dropNullValues). Encode the wrapper just as the base manifest.
		return base, nil
	}
	// Splice `,"id":"..."` before the closing brace.
	if len(base) < 2 || base[len(base)-1] != '}' {
		return base, nil
	}
	idBytes, err := json.Marshal(w.ID.String())
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(base)+len(idBytes)+8)
	out = append(out, base[:len(base)-1]...)
	if len(base) > 2 {
		out = append(out, ',')
	}
	out = append(out, []byte(`"id":`)...)
	out = append(out, idBytes...)
	out = append(out, '}')
	return out, nil
}

// UnmarshalJSON reads both forms (with or without `id`).
func (w *FileManifestWithID) UnmarshalJSON(data []byte) error {
	var alias struct {
		FileManifest
		ID *string `json:"id,omitempty"`
	}
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	w.FileManifest = alias.FileManifest
	if alias.ID != nil {
		id, err := uuid.Parse(*alias.ID)
		if err != nil {
			return err
		}
		w.FileManifest.ID = &id
	}
	return nil
}

// PublishAssetResult is the JSON document written to publish.json. Mirrors
// com.pennsieve.publish.models.PublishAssetResult.
type PublishAssetResult struct {
	ExternalIDToPackagePath PackageExternalIDMap `json:"externalIdToPackagePath"`
	PackageManifests        []FileManifestWithID `json:"packageManifests"`
	BannerKey               string               `json:"bannerKey"`
	BannerManifest          FileManifestWithID   `json:"bannerManifest"`
	ReadmeKey               string               `json:"readmeKey"`
	ReadmeManifest          FileManifestWithID   `json:"readmeManifest"`
	ChangelogKey            string               `json:"changelogKey"`
	ChangelogManifest       FileManifestWithID   `json:"changelogManifest"`
}

// ExportedMetadataResult is the JSON document written to
// metadata_intermediate_manifest.json by the metadata-publish service.
type ExportedMetadataResult struct {
	Manifests []FileManifest `json:"manifests"`
}

// TempPublishResults is the JSON document written to outputs.json.
type TempPublishResults struct {
	ReadmeKey       string  `json:"readmeKey"`
	ChangelogKey    string  `json:"changelogKey"`
	BannerKey       string  `json:"bannerKey"`
	TotalSize       int64   `json:"totalSize"`
	ManifestVersion *string `json:"manifestVersion,omitempty"`
}

// DatasetMetadataV5_0 is the dataset-level manifest written to manifest.json.
type DatasetMetadataV5 struct {
	PennsieveDatasetID  int                            `json:"pennsieveDatasetId"`
	Version             int                            `json:"version"`
	Revision            *int                           `json:"revision,omitempty"`
	Name                string                         `json:"name"`
	Description         string                         `json:"description"`
	Creator             PublishedContributor           `json:"creator"`
	Contributors        []PublishedContributor         `json:"contributors"`
	SourceOrganization  string                         `json:"sourceOrganization"`
	Keywords            []string                       `json:"keywords"`
	DatePublished       string                         `json:"datePublished"` // YYYY-MM-DD (LocalDate)
	License             *string                        `json:"license,omitempty"`
	ID                  string                         `json:"@id"` // DOI URL
	Publisher           string                         `json:"publisher"`
	Context             string                         `json:"@context"`
	Type                string                         `json:"@type"`
	SchemaVersion       string                         `json:"schemaVersion"`
	Collections         *[]PublishedCollection         `json:"collections,omitempty"`
	RelatedPublications *[]PublishedExternalPublication `json:"relatedPublications,omitempty"`
	Files               []FileManifest                 `json:"files"`
	Release             *ReleaseMetadataV5              `json:"release,omitempty"`
	References          *ReferenceMetadataV5            `json:"references,omitempty"`
	PennsieveSchemaVer  string                         `json:"pennsieveSchemaVersion"`
}

// NewDatasetMetadataV5 constructs the metadata with the Scala defaults.
func NewDatasetMetadataV5() DatasetMetadataV5 {
	return DatasetMetadataV5{
		Publisher:          "The University of Pennsylvania",
		Context:            "http://schema.org/",
		Type:               "Dataset",
		SchemaVersion:      "http://schema.org/version/3.7/",
		PennsieveSchemaVer: "5.0",
	}
}

// ReleaseMetadataV5 is an optional sub-document for release datasets.
type ReleaseMetadataV5 struct {
	Origin string `json:"origin"`
	URL    string `json:"url"`
	Label  string `json:"label"`
	Marker string `json:"marker"`
}

// ReferenceMetadataV5 is an optional sub-document containing related DOIs.
type ReferenceMetadataV5 struct {
	IDs []string `json:"ids"`
}

// PackageExternalIDMap is a JSON object mapping ExternalId -> S3 path. Both
// node-id (string) and int-id (numeric, but stringified for the key) entries
// are present per package.
type PackageExternalIDMap map[string]string

// SortFileManifests sorts a slice in lexicographic path order, mirroring
// the Scala FileManifest Ordered[FileManifest] implementation which uses
// NameFileComparator on the file path.
func SortFileManifests(in []FileManifest) {
	// Use a path-aware case-insensitive sort similar to NameFileComparator.
	// In practice the Scala comparator falls back to case-sensitive when
	// paths differ only in case; keep that behavior with a stable sort.
	sortByPath(in)
}

// FormatPublishDate returns LocalDate.now() in ISO format (YYYY-MM-DD).
func FormatPublishDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// DOIURL returns the canonical https://doi.org URL for a DOI value.
func DOIURL(doi string) string {
	return "https://doi.org/" + doi
}

// ExternalIDKey stringifies an external ID (int or node string) for use as a
// JSON-object key in PackageExternalIDMap. Mirrors Scala
// ExternalId.externalIdKeyEncoder.
func ExternalIDKey(id any) string {
	switch v := id.(type) {
	case int:
		return strconv.Itoa(v)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case string:
		return v
	default:
		return ""
	}
}

// FileNameFromPath returns the basename of a key/path. Mirrors
// FilenameUtils.getName behavior used throughout the Scala code.
func FileNameFromPath(p string) string {
	if p == "" {
		return ""
	}
	// FilenameUtils handles both \ and / separators; we only need /.
	return path.Base(strings.TrimRight(p, "/"))
}
