//go:build bundleddata

package main

import (
	"embed"
	"io/fs"
)

// Standalone public offline build. Only the four open dictionary packages are embedded.
//
//go:embed data/lexicon.json.gz data/hesychius.json.gz data/*-pos.json.gz
var embeddedData embed.FS

func embeddedRuntimeData() fs.FS { sub, _ := fs.Sub(embeddedData, "data"); return sub }
