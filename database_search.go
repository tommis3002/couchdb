package couchdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// SearchRequest represents the parameters for a full-text search query.
// It is intended to be used with the POST method.
type SearchRequest struct {
	Query       string      `json:"q"`
	Bookmark    string      `json:"bookmark,omitempty"`
	Counts      []string    `json:"counts,omitempty"`
	GroupField  string      `json:"group_field,omitempty"`
	GroupLimit  *int        `json:"group_limit,omitempty"`
	GroupSort   interface{} `json:"group_sort,omitempty"`
	Highlight   interface{} `json:"highlight_fields,omitempty"`
	IncludeDocs *bool       `json:"include_docs,omitempty"`
	Limit       *int        `json:"limit,omitempty"`
	Ranges      interface{} `json:"ranges,omitempty"`
	Sort        interface{} `json:"sort,omitempty"`
	Stale       string      `json:"stale,omitempty"`
}

// SearchResponse is the typical response returned by the search endpoint.
type SearchResponse struct {
	TotalRows int         `json:"total_rows"`
	Bookmark  string      `json:"bookmark"`
	Rows      []SearchRow `json:"rows"`
	Counts    interface{} `json:"counts,omitempty"`
	Ranges    interface{} `json:"ranges,omitempty"`
}

// SearchRow is a single matching element in the search response.
type SearchRow struct {
	ID    string          `json:"id"`
	Order []interface{}   `json:"order"`
	Fields interface{}    `json:"fields"`
	Doc   json.RawMessage `json:"doc,omitempty"`
}

// Search executes a Lucene-based Full-Text Search against a defined design document and index.
// Note: This requires a search plugin like Clouseau or Nouveau to be configured in your CouchDB cluster.
func (db *DB) Search(ctx context.Context, designDoc, indexName string, reqData SearchRequest) (*SearchResponse, error) {
	// Send as POST so we don't have to URL-encode complex properties
	path := fmt.Sprintf("/%s/_design/%s/_search/%s", db.Name, designDoc, indexName)
	
	req, err := db.client.newRequest(ctx, http.MethodPost, path, reqData)
	if err != nil {
		return nil, err
	}

	var resp SearchResponse
	_, err = db.client.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
