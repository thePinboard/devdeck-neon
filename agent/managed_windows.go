//go:build managed

package main

import "embed"

// The Windows Installer package supplies its sibling files.
var payload embed.FS
