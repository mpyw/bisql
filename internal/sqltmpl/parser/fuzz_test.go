package parser_test

import (
	"strings"
	"testing"

	"github.com/mpyw/bisql/internal/sqltmpl/parser"
)

var fuzzSeeds = []string{
	"",
	"select 1",
	"select * from t where a = /*a*/'x' and b > /*b*/0",
	"select id from t where id in /*ids*/(1, 2)",
	"select 1 /*%if a*/x/*%elseif b*/y/*%else*/z/*%end*/",
	"select 0/*%for c in cols*/, /*c*/0/*%end*/ id from t",
	"select 1 /** c */ /*# c2 */ -- line\n from `t`",
	"a = /*a*/1::bigint",
	"'{}' \"id\" `x`",
	"-0 line\xa1#\x9b", // regression: the signed-number spin found earlier
}

// FuzzParse asserts the parser never panics and, when it succeeds on input without a
// dropped parser-comment (/*%!) or delimiter (;), reproduces the input exactly.
func FuzzParse(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		node, err := parser.Parse(src)
		if err != nil {
			return // rejecting malformed input is fine; it must not panic
		}
		if strings.Contains(src, "/*%!") || strings.Contains(src, ";") {
			return // intentionally non-lossless
		}
		if got := node.Text(); got != src {
			t.Fatalf("lossless round-trip failed\n got: %q\nwant: %q", got, src)
		}
	})
}
