// Package prop provides lightweight reactive value readers for component Options structs.
//
// Text and Bool are Go type aliases for func() string and func() bool so callers
// can pass signal getters, closures, or package helpers directly and components
// can forward non-nil readers straight into MyGo bindings without casts or extra
// generic instantiations.
package prop
