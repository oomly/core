// Package version exposes the build revision for startup logs.
package version

import "log/slog"

// Commit and Branch are populated by the linker at build time.
var (
	Commit string
	Branch string
)

var (
	CommitAttr = slog.Attr{Key: "commit", Value: slog.StringValue(Commit)}
	BranchAttr = slog.Attr{Key: "branch", Value: slog.StringValue(Branch)}
)
