// Package juliapkg serves the juliapkg plain-HTTP package tree through easy-registry.
//
// juliapkg has no protocol of its own: a client fetches an index file and then the
// artefact it names. That is exactly the path-keyed pull-through cache the
// httpcache library implements, so this package is a thin pin: it registers
// the single tree "juliapkg".
package juliapkg

import hcache "github.com/easydev-org/easy-registry-httpcache"

func init() { hcache.Register("juliapkg") }
