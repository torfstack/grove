package drive

import (
	"context"
	"io"
)

const ShortcutMIME = "application/vnd.google-apps.shortcut"

type File struct {
	Owner                                                       string `json:"-"`
	ResourceKey                                                 string `json:"-"`
	CanEdit                                                     bool   `json:"-"`
	CanAddChildren                                              bool   `json:"can_add_children,omitempty"`
	CanModifyContent                                            bool   `json:"can_modify_content,omitempty"`
	TargetID                                                    string `json:"target_id,omitempty"`
	TargetMIME                                                  string `json:"target_mime,omitempty"`
	TargetKey                                                   string `json:"-"`
	ID, Name, MIMEType, MD5, Version, ModifiedTime, DriveID     string
	HeadRevisionID                                              string
	Parents                                                     []string
	Size                                                        int64
	HasSize, OwnedByMe, CanDownload, Trashed, ExplicitlyTrashed bool
	Properties                                                  map[string]string
}
type Page struct {
	Files      []File
	NextToken  string
	Incomplete bool
}
type Create struct {
	Name, MIMEType, ParentID string
	Properties               map[string]string
}
type API interface {
	Get(context.Context, string) (File, error)
	List(context.Context, string, string) (Page, error)
	Download(context.Context, string, io.Writer) error
	Create(context.Context, Create, io.Reader) (File, error)
	Trash(context.Context, string) error
}

type Revision struct {
	ID, MD5, ModifiedTime string
	Size                  int64
	HasSize, KeepForever  bool
}

type SyncMutationAPI interface {
	API
	GenerateIDs(context.Context, int) ([]string, error)
	CreateWithID(context.Context, string, Create, io.Reader, int64) (File, error)
	UpdateContent(context.Context, string, Update, io.Reader, int64) (File, error)
	ListRevisions(context.Context, string) ([]Revision, error)
	SetRevisionKeepForever(context.Context, string, string, bool) error
	DownloadRevision(context.Context, string, string, io.Writer) error
}

const FolderMIME = "application/vnd.google-apps.folder"

type wireFile struct {
	Owners []struct {
		DisplayName string `json:"displayName"`
	} `json:"owners"`
	ResourceKey string `json:"resourceKey"`
	Shortcut    struct {
		TargetID   string `json:"targetId"`
		TargetMIME string `json:"targetMimeType"`
		TargetKey  string `json:"targetResourceKey"`
	} `json:"shortcutDetails"`
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	MIMEType          string            `json:"mimeType"`
	MD5               string            `json:"md5Checksum"`
	Version           string            `json:"version"`
	ModifiedTime      string            `json:"modifiedTime"`
	HeadRevisionID    string            `json:"headRevisionId"`
	DriveID           string            `json:"driveId"`
	Parents           []string          `json:"parents"`
	Size              *int64            `json:"size,string"`
	OwnedByMe         bool              `json:"ownedByMe"`
	Trashed           bool              `json:"trashed"`
	ExplicitlyTrashed bool              `json:"explicitlyTrashed"`
	Properties        map[string]string `json:"appProperties"`
	Capabilities      struct {
		CanEdit          bool `json:"canEdit"`
		CanDownload      bool `json:"canDownload"`
		CanModifyContent bool `json:"canModifyContent"`
		CanAddChildren   bool `json:"canAddChildren"`
	} `json:"capabilities"`
}

func (w wireFile) file() File {
	f := File{ID: w.ID, Name: w.Name, MIMEType: w.MIMEType, MD5: w.MD5, Version: w.Version, ModifiedTime: w.ModifiedTime, HeadRevisionID: w.HeadRevisionID, DriveID: w.DriveID, Parents: w.Parents, OwnedByMe: w.OwnedByMe, CanDownload: w.Capabilities.CanDownload, Trashed: w.Trashed, ExplicitlyTrashed: w.ExplicitlyTrashed, Properties: w.Properties}
	if len(w.Owners) > 0 {
		f.Owner = w.Owners[0].DisplayName
	}
	f.ResourceKey, f.CanEdit = w.ResourceKey, w.Capabilities.CanEdit
	f.TargetID, f.TargetMIME, f.TargetKey = w.Shortcut.TargetID, w.Shortcut.TargetMIME, w.Shortcut.TargetKey
	f.CanModifyContent, f.CanAddChildren = w.Capabilities.CanModifyContent, w.Capabilities.CanAddChildren
	if w.Size != nil {
		f.HasSize = true
		f.Size = *w.Size
	}
	return f
}

type Update struct {
	Name, AddParent, RemoveParent, MIMEType string
	ContentChanged                          bool
}
type MutationAPI interface {
	API
	Update(context.Context, string, Update, io.Reader) (File, error)
}

type resourceKey struct{}

// WithTargetKey scopes the link's resource key to reads during this traversal.
func WithTargetKey(ctx context.Context, shortcut File) context.Context {
	if shortcut.TargetKey == "" {
		return ctx
	}
	return context.WithValue(ctx, resourceKey{}, shortcut.TargetID+"/"+shortcut.TargetKey)
}
