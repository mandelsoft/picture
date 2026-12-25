// Package lib is the library of picture descriptions: one file per
// component (or a set of related definitions), embedded into the program.
// Descriptions include them by name (include: [cloud]). Further library
// directories are given by the environment variable PICTURE_LIB (a list
// of directories, searched first).
package lib

import "embed"

// FS contains the descriptions of the library.
//
//go:embed *.yaml
var FS embed.FS
