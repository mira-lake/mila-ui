// Package prop provides lightweight reactive value readers for component Options structs.
//
// Text, Bool, Int, Float32, and Float64 are Go type aliases for zero-argument
// getter functions so callers can pass signal getters, closures, or package
// helpers directly and components can forward non-nil readers straight into
// MyGo bindings without casts or extra generic instantiations.
package prop
