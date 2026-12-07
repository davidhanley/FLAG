// Package repl exposes FLAG project REPL hosts to generated applications.
package repl

import (
	"io"

	host "flag-lang/internal/repl"
)

type Binding = host.Binding
type RunOptions = host.RunOptions

func RunProject(input io.Reader, output io.Writer, opts RunOptions) error {
	return host.RunProject(input, output, opts)
}

func StartProject(opts RunOptions, port int) error {
	return host.StartProject(opts, port)
}
