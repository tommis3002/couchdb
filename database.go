package couchdb

import (
	"context"
	"fmt"
	"net/http"
)

// DB represents a CouchDB database instance.
type DB struct {
	client *Client
	Name   string
}

// Database represents a response structure for DB info.
type DatabaseInfo struct {
	DBName             string      `json:"db_name"`
	DocCount           int         `json:"doc_count"`
	DocDelCount        int         `json:"doc_del_count"`
	PurgeSeq           interface{} `json:"purge_seq"`
	Sizes              Sizes       `json:"sizes"`
}

type Sizes struct {
	File     int `json:"file"`
	External int `json:"external"`
	Active   int `json:"active"`
}

// AllDBs returns a list of all databases on the CouchDB server.
func (c *Client) AllDBs(ctx context.Context) ([]string, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/_all_dbs", nil)
	if err != nil {
		return nil, err
	}

	var dbs []string
	_, err = c.do(req, &dbs)
	if err != nil {
		return nil, err
	}

	return dbs, nil
}

// CreateDB creates a new database with the given name.
func (c *Client) CreateDB(ctx context.Context, name string) error {
	req, err := c.newRequest(ctx, http.MethodPut, fmt.Sprintf("/%s", name), nil)
	if err != nil {
		return err
	}

	_, err = c.do(req, nil)
	return err
}

// DeleteDB deletes a database by name.
func (c *Client) DeleteDB(ctx context.Context, name string) error {
	req, err := c.newRequest(ctx, http.MethodDelete, fmt.Sprintf("/%s", name), nil)
	if err != nil {
		return err
	}

	_, err = c.do(req, nil)
	return err
}

// DB returns a handle to a specific database for performing document operations.
func (c *Client) DB(name string) *DB {
	return &DB{
		client: c,
		Name:   name,
	}
}

// Info returns information about the database.
func (db *DB) Info(ctx context.Context) (*DatabaseInfo, error) {
	req, err := db.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/%s", db.Name), nil)
	if err != nil {
		return nil, err
	}

	var info DatabaseInfo
	_, err = db.client.do(req, &info)
	if err != nil {
		return nil, err
	}

	return &info, nil
}
