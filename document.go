package couchdb

import (
	"context"
	"fmt"
	"net/http"
)

// DocumentResponse is the response returned by CouchDB when creating/updating/deleting a document.
type DocumentResponse struct {
	OK  bool   `json:"ok"`
	ID  string `json:"id"`
	Rev string `json:"rev"`
}

// GetDoc fetches a document with the given id into the provided dest struct.
// dest must be a pointer to a struct that can be JSON unmarshaled.
func (db *DB) GetDoc(ctx context.Context, id string, dest interface{}) error {
	req, err := db.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/%s/%s", db.Name, id), nil)
	if err != nil {
		return err
	}

	_, err = db.client.do(req, dest)
	return err
}

// PutDoc creates or updates a document with the given id.
// Note: If you are updating, the doc MUST contain the _rev field.
// The document should ideally map "_id" and "_rev" appropriately.
func (db *DB) PutDoc(ctx context.Context, id string, doc interface{}) (*DocumentResponse, error) {
	req, err := db.client.newRequest(ctx, http.MethodPut, fmt.Sprintf("/%s/%s", db.Name, id), doc)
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

// PostDoc creates a new document without specifying an ID, letting CouchDB assign one.
func (db *DB) PostDoc(ctx context.Context, doc interface{}) (*DocumentResponse, error) {
	req, err := db.client.newRequest(ctx, http.MethodPost, fmt.Sprintf("/%s", db.Name), doc)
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

// DeleteDoc deletes a document by its id and revision.
func (db *DB) DeleteDoc(ctx context.Context, id, rev string) (*DocumentResponse, error) {
	path := fmt.Sprintf("/%s/%s?rev=%s", db.Name, id, rev)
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
