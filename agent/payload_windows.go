//go:build !managed

package main

import "embed"

//go:embed payload
var payload embed.FS
