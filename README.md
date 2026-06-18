# CouchDB Go SDK

A simple and elegant Go SDK for interacting with Apache CouchDB.

## Installation

```bash
go get github.com/tommis3002/couchdb
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tommis3002/couchdb"
)

type MyDoc struct {
	ID    string `json:"_id,omitempty"`
	Rev   string `json:"_rev,omitempty"`
	Title string `json:"title"`
}

func main() {
	client, err := couchdb.NewClient("http://127.0.0.1:5984", "admin", "password")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Check connection
	if err := client.Ping(ctx); err != nil {
		log.Fatal("Could not ping CouchDB:", err)
	}

	// Create a database
	dbName := "testdb"
	_ = client.CreateDB(ctx, dbName)

	db := client.DB(dbName)

	// Create a new document
	doc := MyDoc{ID: "doc1", Title: "Hello CouchDB"}
	resp, err := db.PutDoc(ctx, doc.ID, doc)
	if err != nil {
		log.Fatal("Failed to create doc:", err)
	}
	fmt.Printf("Created doc with Rev: %s\n", resp.Rev)

	// Get the document
	var fetched MyDoc
	if err := db.GetDoc(ctx, "doc1", &fetched); err != nil {
		log.Fatal("Failed to fetch doc:", err)
	}
	fmt.Printf("Fetched doc: %s\n", fetched.Title)

	// Delete the document
	if _, err := db.DeleteDoc(ctx, fetched.ID, fetched.Rev); err != nil {
		log.Fatal("Failed to delete doc:", err)
	}

	// Delete the database
	_ = client.DeleteDB(ctx, dbName)
}
```

## Advanced Usage

### Mango Queries (`_find`)
CouchDB's advanced querying syntax allows for Mongo-like structure to find documents.
```go
// Find documents with title prefix "Hello"
query := couchdb.FindRequest{
    Selector: map[string]interface{}{
        "title": map[string]interface{}{
            "$regex": "^Hello",
        },
    },
    Limit: couchdb.IntPtr(10),
}

resp, err := db.Find(ctx, query)
if err == nil {
    for _, rawDoc := range resp.Docs {
        var d MyDoc
        json.Unmarshal(rawDoc, &d)
        fmt.Println("Found:", d.Title)
    }
}
```

### Fetch all docs (`_all_docs`)
Extract a robust list of documents natively sorted by ID or index keys.
```go
opts := couchdb.AllDocsOptions{
    IncludeDocs: couchdb.BoolPtr(true),
    Limit:       couchdb.IntPtr(50),
}
allDocs, err := db.AllDocs(ctx, opts)
```

### Bulk Operations (`_bulk_docs`)
Insert, update, or delete multiple documents at once.
```go
docs := []interface{}{
    MyDoc{ID: "batch1", Title: "First in Batch"},
    MyDoc{ID: "batch2", Title: "Second in Batch"},
}
bulkResp, err := db.BulkDocs(ctx, docs)
```

### Tracking Feeds (`_changes`)
Listen statically or synchronously for changes happening inside the DB.
```go
opts := couchdb.ChangesOptions{
    Since:       "now",
    IncludeDocs: couchdb.BoolPtr(true),
    Limit:       couchdb.IntPtr(10),
}
changes, err := db.Changes(ctx, opts)
```

### Full-Text Search (`_search`)
Perform Lucene-based full text searches (requires Clouseau/Nouveau plugin enabled on your cluster).
```go
searchReq := couchdb.SearchRequest{
    Query:       "description:awesome AND name:couch*",
    IncludeDocs: couchdb.BoolPtr(true),
    Limit:       couchdb.IntPtr(10),
}
// queries /_design/my_design_doc/_search/my_search_index
results, err := db.Search(ctx, "my_design_doc", "my_search_index", searchReq)
```

### Design Documents & MapReduce Views
Manage your data's architecture by syncing Design Documents and natively executing MapReduce views.
```go
// 1. Install a design document
ddoc := &couchdb.DesignDocument{
    Views: map[string]couchdb.ViewDef{
        "by_relevance": {
            Map: `function(doc) { emit(doc.score, null); }`,
        },
    },
}
_, err := db.PutDesignDoc(ctx, "my_ddoc", ddoc)

// 2. Query the MapReduce view
viewOpts := couchdb.ViewOptions{
    Descending:  couchdb.BoolPtr(true),
    IncludeDocs: couchdb.BoolPtr(true),
    Limit:       couchdb.IntPtr(5),
}
// queries /_design/my_ddoc/_view/by_relevance
viewResp, err := db.View(ctx, "my_ddoc", "by_relevance", viewOpts)
```

## Features Supported

- Setup connection with Basic Auth
- Server Ping & List Databases (`_all_dbs`)
- Create and Delete Database
- Get Database Info
- Create / Update Documents (PUT), Create without ID (POST)
- Get By ID (GET), Delete Docs (DELETE)
- **Design Documents Management** (`_design/`)
- **MapReduce View Execution (`_view`)**
- **Mango Queries (`_find`)**
- **Bulk Operations (`_bulk_docs`)**
- **Retrieve All Documents (`_all_docs`)**
- **Database Changes Feed (`_changes`)**
- **Full-Text Search (`_search`)**
- **Database Compaction (`_compact`)**

## Configuration via Viper
This SDK natively supports Viper, a widely used Go configuration tool. You can marshal your YAML or JSON configurations seamlessly:

```yaml
# config.yaml
couchdb:
  url: "http://127.0.0.1:5984"
  username: "admin"
  password: "password"
```

```go
import "github.com/spf13/viper"

viper.SetConfigName("config")
viper.AddConfigPath(".")
err := viper.ReadInConfig()

// Isolate the CouchDB sub-tree and initialize!
client, err := couchdb.NewClientFromViper(viper.Sub("couchdb"))
```

Note: Helper pointers like `couchdb.IntPtr` and `couchdb.BoolPtr` might need to be defined in your codebase if you want native dereferencing of option structs.
