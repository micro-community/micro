// Package upstreamv5 provides opt-in compatibility with the original
// github.com/micro/micro/v5 platform.
//
// It is separate from compat/v3, which covers the community fork's in-tree
// legacy implementation. This package currently supports Registry adaptation
// unary client/server calls and Registry.Watch server streaming. Other
// streaming methods and network option differences are not claimed.
package upstreamv5
