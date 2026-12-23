package sqlschema

import "embed"

//go:embed ddl.sql constraints.sql index.sql funct.sql safe.sql
var FS embed.FS

var OrderedFiles = []string{
	"ddl.sql",
	"constraints.sql",
	"index.sql",
	"funct.sql",
	"safe.sql",
}
