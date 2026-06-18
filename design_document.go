package couchdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// DesignDocument represents the structure of a CouchDB Design Document.
type DesignDocument struct {
	ID                  string                 `json:"_id,omitempty"`
	Rev                 string                 `json:"_rev,omitempty"`
	Language            string                 `json:"language,omitempty"`
	Views               map[string]ViewDef     `json:"views,omitempty"`
	Indexes             map[string]IndexDef    `json:"indexes,omitempty"` // For Lucene Search
	Shows               map[string]string      `json:"shows,omitempty"`
	Lists               map[string]string      `json:"lists,omitempty"`
	Updates             map[string]string      `json:"updates,omitempty"`
	Filters             map[string]string      `json:"filters,omitempty"`
	ValidateDocUpdate   string                 `json:"validate_doc_update,omitempty"`
	Autoupdate          *bool                  `json:"autoupdate,omitempty"`
}

// ViewDef represents a map/reduce function definition in a Data Document.
type ViewDef struct {
	Map    string `json:"map"`
	Reduce string `json:"reduce,omitempty"`
}

// IndexDef represents an index definition for CouchDB Full-text search plugins.
type IndexDef struct {
	Index    string `json:"index"`
	Analyzer string `json:"analyzer,omitempty"`
}

// GetDesignDoc retrieves a design document by its name (excluding the "_design/" prefix).
func (db *DB) GetDesignDoc(ctx context.Context, ddocName string) (*DesignDocument, error) {
	req, err := db.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/%s/_design/%s", db.Name, ddocName), nil)
	if err != nil {
		return nil, err
	}

	var ddoc DesignDocument
	_, err = db.client.do(req, &ddoc)
	if err != nil {
		return nil, err
	}

	return &ddoc, nil
}

// PutDesignDoc creates or updates a design document.
// The ddocName should be specified without the "_design/" prefix.
// The provided ddoc struct does not need to have the `_id` field populated automatically, as the path handles it.
// However, if you are updating, the `_rev` field must be populated.
func (db *DB) PutDesignDoc(ctx context.Context, ddocName string, ddoc *DesignDocument) (*DocumentResponse, error) {
	// Let's enforce the correct ID if not set
	ddoc.ID = fmt.Sprintf("_design/%s", ddocName)
	if ddoc.Language == "" {
		ddoc.Language = "javascript"
	}

	req, err := db.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/%s/_design/%s", db.Name, ddocName), ddoc)
	if err != nil {
		return nil, err
	}

	var docResp DocumentResponse
	_, err = db.client.do(req, &docResp)
	if err != nil {
		return nil, err
	}

	return &docResp, nil
}

// DeleteDesignDoc deletes a design document by name and revision.
func (db *DB) DeleteDesignDoc(ctx context.Context, ddocName, rev string) (*DocumentResponse, error) {
	path := fmt.Sprintf("/%s/_design/%s?rev=%s", db.Name, ddocName, rev)
	req, err := db.client.newRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}

	var docResp DocumentResponse
	_, err = db.client.do(req, &docResp)
	if err != nil {
		return nil, err
	}

	return &docResp, nil
}

// ViewOptions holds query parameters for executing MapReduce Views.
// It shares most of the options from AllDocsOptions.
type ViewOptions struct {
	Conflicts       *bool   `json:"conflicts,omitempty"`
	Descending      *bool   `json:"descending,omitempty"`
	EndKey          interface{} `json:"endkey,omitempty"` // Views allow complex objects as keys
	EndKeyDocID     string  `json:"endkey_docid,omitempty"`
	Group           *bool   `json:"group,omitempty"`
	GroupLevel      *int    `json:"group_level,omitempty"`
	IncludeDocs     *bool   `json:"include_docs,omitempty"`
	InclusiveEnd    *bool   `json:"inclusive_end,omitempty"`
	Key             interface{} `json:"key,omitempty"`
	Keys            []interface{} `json:"keys,omitempty"`
	Limit           *int    `json:"limit,omitempty"`
	Reduce          *bool   `json:"reduce,omitempty"`
	Skip            *int    `json:"skip,omitempty"`
	StartKey        interface{} `json:"startkey,omitempty"`
	StartKeyDocID   string  `json:"startkey_docid,omitempty"`
	UpdateSeq       *bool   `json:"update_seq,omitempty"`
}

// View executes a defined MapReduce view within a specific design document.
// The response structure uses `AllDocsResponse` since both underlying endpoints return the identical format.
func (db *DB) View(ctx context.Context, ddocName, viewName string, options ViewOptions) (*AllDocsResponse, error) {
	method := http.MethodGet
	path := fmt.Sprintf("/%s/_design/%s/_view/%s", db.Name, ddocName, viewName)
	var body interface{}

	// If specific keys are requested, POST is required.
	if len(options.Keys) > 0 {
		method = http.MethodPost
		body = map[string]interface{}{"keys": options.Keys}
	}

	// serialize complex keys gracefully
	marshalKey := func(k interface{}) string {
		b, err := json.Marshal(k)
		if err != nil {
			return ""
		}
		return string(b)
	}

	params := url.Values{}
	if options.Conflicts != nil { params.Set("conflicts", fmt.Sprintf("%t", *options.Conflicts)) }
	if options.Descending != nil { params.Set("descending", fmt.Sprintf("%t", *options.Descending)) }
	if options.EndKey != nil { params.Set("endkey", marshalKey(options.EndKey)) }
	if options.EndKeyDocID != "" { params.Set("endkey_docid", options.EndKeyDocID) }
	if options.Group != nil { params.Set("group", fmt.Sprintf("%t", *options.Group)) }
	if options.GroupLevel != nil { params.Set("group_level", fmt.Sprintf("%d", *options.GroupLevel)) }
	if options.IncludeDocs != nil { params.Set("include_docs", fmt.Sprintf("%t", *options.IncludeDocs)) }
	if options.InclusiveEnd != nil { params.Set("inclusive_end", fmt.Sprintf("%t", *options.InclusiveEnd)) }
	if options.Key != nil { params.Set("key", marshalKey(options.Key)) }
	if options.Limit != nil { params.Set("limit", fmt.Sprintf("%d", *options.Limit)) }
	if options.Reduce != nil { params.Set("reduce", fmt.Sprintf("%t", *options.Reduce)) }
	if options.Skip != nil { params.Set("skip", fmt.Sprintf("%d", *options.Skip)) }
	if options.StartKey != nil { params.Set("startkey", marshalKey(options.StartKey)) }
	if options.StartKeyDocID != "" { params.Set("startkey_docid", options.StartKeyDocID) }
	if options.UpdateSeq != nil { params.Set("update_seq", fmt.Sprintf("%t", *options.UpdateSeq)) }

	if len(params) > 0 {
		path = fmt.Sprintf("%s?%s", path, params.Encode())
	}

	req, err := db.client.newRequest(ctx, method, path, body)
	if err != nil {
		return nil, err
	}

	var resp AllDocsResponse
	_, err = db.client.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
