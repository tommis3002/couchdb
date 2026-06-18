package couchdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// BulkDocsRequest represents a request to insert/update multiple documents.
type BulkDocsRequest struct {
	Docs []interface{} `json:"docs"`
}

// BulkDocsResponse represents the response from a bulk docs request.
type BulkDocResponse struct {
	ID     string `json:"id,omitempty"`
	Rev    string `json:"rev,omitempty"`
	Error  string `json:"error,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// BulkDocs allows you to create and update multiple documents at the same time within a single request.
func (db *DB) BulkDocs(ctx context.Context, docs []interface{}) ([]BulkDocResponse, error) {
	reqData := BulkDocsRequest{Docs: docs}
	req, err := db.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/%s/_bulk_docs", db.Name), reqData)
	if err != nil {
		return nil, err
	}

	var resp []BulkDocResponse
	_, err = db.client.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// FindRequest represents a Mango query for the _find endpoint.
type FindRequest struct {
	Selector interface{} `json:"selector"`
	Limit    *int        `json:"limit,omitempty"`
	Skip     *int        `json:"skip,omitempty"`
	Sort     interface{} `json:"sort,omitempty"`
	Fields   []string    `json:"fields,omitempty"`
	UseIndex interface{} `json:"use_index,omitempty"`
	Bookmark string      `json:"bookmark,omitempty"`
}

// FindResponse represents the output of a Mango query.
type FindResponse struct {
	Docs     []json.RawMessage `json:"docs"`
	Bookmark string            `json:"bookmark,omitempty"`
	Warning  string            `json:"warning,omitempty"`
}

// Find executes a Mango query against the database.
func (db *DB) Find(ctx context.Context, query FindRequest) (*FindResponse, error) {
	req, err := db.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/%s/_find", db.Name), query)
	if err != nil {
		return nil, err
	}

	var resp FindResponse
	_, err = db.client.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// Compact triggers the compaction process for the database.
func (db *DB) Compact(ctx context.Context) error {
	req, err := db.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/%s/_compact", db.Name), nil)
	if err != nil {
		return err
	}

	var docResp DocumentResponse
	_, err = db.client.do(req, &docResp)
	return err
}

// AllDocsOptions holds query parameters for the _all_docs endpoint.
// https://docs.couchdb.org/en/stable/api/database/bulk-api.html#db-all-docs
type AllDocsOptions struct {
	Conflicts       *bool   `json:"conflicts,omitempty"`
	Descending      *bool   `json:"descending,omitempty"`
	EndKey          string  `json:"endkey,omitempty"`
	EndKeyDocID     string  `json:"endkey_docid,omitempty"`
	IncludeDocs     *bool   `json:"include_docs,omitempty"`
	InclusiveEnd    *bool   `json:"inclusive_end,omitempty"`
	Key             string  `json:"key,omitempty"`
	Keys            []string `json:"keys,omitempty"`
	Limit           *int    `json:"limit,omitempty"`
	Skip            *int    `json:"skip,omitempty"`
	StartKey        string  `json:"startkey,omitempty"`
	StartKeyDocID   string  `json:"startkey_docid,omitempty"`
	UpdateSeq       *bool   `json:"update_seq,omitempty"`
}

// AllDocsResponse is the response from _all_docs
type AllDocsResponse struct {
	TotalRows int            `json:"total_rows"`
	Offset    int            `json:"offset"`
	Rows      []AllDocsRow   `json:"rows"`
	UpdateSeq interface{}    `json:"update_seq,omitempty"`
}

// AllDocsRow represents a single row returned in AllDocsResponse
type AllDocsRow struct {
	ID    string          `json:"id"`
	Key   interface{}     `json:"key"`
	Value interface{}     `json:"value"`
	Doc   json.RawMessage `json:"doc,omitempty"`
	Error string          `json:"error,omitempty"`
}

// AllDocs executes a GET or POST against the _all_docs endpoint.
// If options.Keys is provided, it will use POST. Otherwise, it uses GET.
func (db *DB) AllDocs(ctx context.Context, options AllDocsOptions) (*AllDocsResponse, error) {
	method := http.MethodGet
	path := fmt.Sprintf("/%s/_all_docs", db.Name)
	var body interface{}

	// If specific keys are requested, couchdb expects a POST request.
	if len(options.Keys) > 0 {
		method = http.MethodPost
		body = map[string]interface{}{"keys": options.Keys}
	}

	// append query string params based on options
	params := url.Values{}
	if options.Conflicts != nil { params.Set("conflicts", fmt.Sprintf("%t", *options.Conflicts)) }
	if options.Descending != nil { params.Set("descending", fmt.Sprintf("%t", *options.Descending)) }
	if options.EndKey != "" { params.Set("endkey", fmt.Sprintf(`"%s"`, options.EndKey)) }
	if options.EndKeyDocID != "" { params.Set("endkey_docid", options.EndKeyDocID) }
	if options.IncludeDocs != nil { params.Set("include_docs", fmt.Sprintf("%t", *options.IncludeDocs)) }
	if options.InclusiveEnd != nil { params.Set("inclusive_end", fmt.Sprintf("%t", *options.InclusiveEnd)) }
	if options.Key != "" { params.Set("key", fmt.Sprintf(`"%s"`, options.Key)) }
	if options.Limit != nil { params.Set("limit", fmt.Sprintf("%d", *options.Limit)) }
	if options.Skip != nil { params.Set("skip", fmt.Sprintf("%d", *options.Skip)) }
	if options.StartKey != "" { params.Set("startkey", fmt.Sprintf(`"%s"`, options.StartKey)) }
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
