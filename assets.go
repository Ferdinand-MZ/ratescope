package spkdeposito

import "embed"

//go:embed all:web/dist
var WebDistFS embed.FS

//go:embed migrations/*.sql
var MigrationsFS embed.FS
