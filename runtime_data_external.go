//go:build !bundleddata

package main

import "io/fs"

func embeddedRuntimeData() fs.FS { return nil }
