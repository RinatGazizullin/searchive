module github.com/RinatGazizullin/searchive/migrations

go 1.26.0

replace github.com/RinatGazizullin/searchive/sql => ../sql

require (
	github.com/RinatGazizullin/searchive/sql v0.0.0-00010101000000-000000000000
	github.com/pressly/goose/v3 v3.30.2
)

require (
	github.com/mfridman/interpolate v0.2.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)
