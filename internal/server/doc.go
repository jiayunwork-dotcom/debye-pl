// Package server exposes the Debye shielding calculator over HTTP. It
// wires three JSON endpoints:
//
//	POST /api/debye   single evaluation
//	POST /api/scan    density sweep curve
//	GET  /api/example bundled glow-discharge sample
//
// and serves the static assets of web/ so the whole console runs from
// one binary. Every request path returns an error JSON body on
// failure; the server never panics on malformed input.
package server
