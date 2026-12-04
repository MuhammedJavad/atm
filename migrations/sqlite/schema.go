package sqlite

import _ "embed"

// Schema contains the SQLite schema used during database initialization.
//
//go:embed sqlite.sql
var Schema string
