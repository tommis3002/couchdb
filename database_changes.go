package couchdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// ChangesOptions holds query parameters for the _changes endpoint.
type ChangesOptions struct {
	DocIDs          []string    `json:"doc_ids,omitempty"`
	Conflicts       *bool       `json:"conflicts,omitempty"`
	Descending      *bool       `json:"descending,omitempty"`
	Feed            string      `json:"feed,omitempty"` // "normal", "longpoll", or "continuous"
	Filter          string      `json:"filter,omitempty"`
	Heartbeat       *int        `json:"heartbeat,omitempty"`
	IncludeDocs     *bool       `json:"include_docs,omitempty"`
	Attachments     *bool       `json:"attachments,omitempty"`
	AttEncodingInfo *bool       `json:"att_encoding_info,omitempty"`
	LastEventID     string      `json:"last-event-id,omitempty"`
	Limit           *int        `json:"limit,omitempty"`
	Since           interface{} `json:"since,omitempty"` // string or int
	Style           string      `json:"style,omitempty"` // "main_only" or "all_docs"
	Timeout         *int        `json:"timeout,omitempty"`
	View            string      `json:"view,omitempty"`
	SeqInterval     *int        `json:"seq_interval,omitempty"`
}

// ChangesResponse is the typical response for a non-continuous _changes request.
type ChangesResponse struct {
	LastSeq interface{}  `json:"last_seq"`
	Pending int          `json:"pending,omitempty"`
	Results []ChangesRow `json:"results"`
}

// ChangesRow represents a single change event.
type ChangesRow struct {
	Seq     interface{}       `json:"seq"`
	ID      string            `json:"id"`
	Changes []ChangeRev       `json:"changes"`
	Deleted bool              `json:"deleted,omitempty"`
	Doc     json.RawMessage   `json:"doc,omitempty"`
}

// ChangeRev holds the revision related to a change.
type ChangeRev struct {
	Rev string `json:"rev"`
}

// Changes queries the _changes feed. 
// Note: For continuous feeds, it is recommended to parse the stream directly from the Client,
// but this method easily supports "normal" or "longpoll" feeds where a single JSON response is expected.
func (db *DB) Changes(ctx context.Context, options ChangesOptions) (*ChangesResponse, error) {
	method := http.MethodGet
	path := fmt.Sprintf("/%s/_changes", db.Name)
	var body interface{}

	// If using the _doc_ids filter, CouchDB supports reading them from a POST body.
	if options.Filter == "_doc_ids" && len(options.DocIDs) > 0 {
		method = http.MethodPost
		body = map[string]interface{}{"doc_ids": options.DocIDs}
	}

	params := url.Values{}
	if options.Conflicts != nil { params.Set("conflicts", fmt.Sprintf("%t", *options.Conflicts)) }
	if options.Descending != nil { params.Set("descending", fmt.Sprintf("%t", *options.Descending)) }
	if options.Feed != "" { params.Set("feed", options.Feed) }
	if options.Filter != "" { params.Set("filter", options.Filter) }
	if options.Heartbeat != nil { params.Set("heartbeat", fmt.Sprintf("%d", *options.Heartbeat)) }
	if options.IncludeDocs != nil { params.Set("include_docs", fmt.Sprintf("%t", *options.IncludeDocs)) }
	if options.Attachments != nil { params.Set("attachments", fmt.Sprintf("%t", *options.Attachments)) }
	if options.AttEncodingInfo != nil { params.Set("att_encoding_info", fmt.Sprintf("%t", *options.AttEncodingInfo)) }
	if options.Limit != nil { params.Set("limit", fmt.Sprintf("%d", *options.Limit)) }
	if options.Since != nil { params.Set("since", fmt.Sprintf("%v", options.Since)) }
	if options.Style != "" { params.Set("style", options.Style) }
	if options.Timeout != nil { params.Set("timeout", fmt.Sprintf("%d", *options.Timeout)) }
	if options.View != "" { params.Set("view", options.View) }
	if options.SeqInterval != nil { params.Set("seq_interval", fmt.Sprintf("%d", *options.SeqInterval)) }

	if len(params) > 0 {
		path = fmt.Sprintf("%s?%s", path, params.Encode())
	}

	req, err := db.client.newRequest(ctx, method, path, body)
	if err != nil {
		return nil, err
	}

	var resp ChangesResponse
	_, err = db.client.do(req, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
