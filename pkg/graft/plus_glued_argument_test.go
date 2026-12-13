package graft_test

import (
	"fmt"
	"strings"
	"testing"
)

// plusGluedDoc holds keys whose names carry a '+', the way a Genesis
// vaultified manifest names them, next to keys whose values a '+' read
// as addition would reach instead. meta.a is 5 and meta.a+0 is "Z", so
// the result shows which reading graft took.
const plusGluedDoc = `
meta:
  __nl+0: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
  __nl+1: "\n"
  __vaultified:
    ca+certificate: CERT
    ca+private_key: KEY
  a: 5
  a+0: Z
  n: 4
  x+certificate: META-XC
x: 9
x+certificate: TOP-XC
certificate: 1
a: 9
a+0: TOP-Z
`

// TestPlusGluedArgumentReadsOneKey pins how graft reads a '+' glued
// between a path and a number or name. In an operator's argument, the
// glued run is one key, as spruce reads it, because spruce splits an
// argument only at spaces and commas. Genesis relies on that when it
// vaultifies a multi-line string that holds a CredHub reference, which
// it rewrites to (( concat meta.__nl+0 meta.__vaultified.<var>+<key> )).
// Outside an argument, a glued '+' before a digit still adds, which is
// what graft documents for (( meta.count+1 )), and a spaced '+' adds
// wherever it appears.
func TestPlusGluedArgumentReadsOneKey(t *testing.T) {
	cases := []struct {
		name string
		expr string
		want string
	}{
		{
			"genesis vaultify concat of a newline key and a vaultified key",
			"(( concat meta.__nl+0 meta.__vaultified.ca+certificate ))",
			"-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\nCERT",
		},
		{
			"genesis vaultify concat with strings and two newline keys",
			`(( concat "key=" meta.__vaultified.ca+private_key meta.__nl+1 meta.__nl+0 "end" ))`,
			"key=KEY\n-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\nend",
		},
		{"glued plus digit in grab reads the key", "(( grab meta.a+0 ))", "Z"},
		{"glued plus digit at the root in grab reads the key", "(( grab a+0 ))", "TOP-Z"},
		{"glued plus name at the root in grab reads the key", "(( grab x+certificate ))", "TOP-XC"},
		{"glued plus name after a dot in grab reads the key", "(( grab meta.x+certificate ))", "META-XC"},
		{"glued plus digit before a fallback reads the key", `(( grab meta.a+0 || "none" ))`, "Z"},
		{"glued plus digit in a fallback reads the key", "(( grab meta.missing || meta.a+0 ))", "Z"},
		{"missing glued key falls back", `(( grab meta.n+1 || "none" ))`, "none"},
		{"spaced plus in grab adds", "(( grab meta.a + 0 ))", "5"},
		{"glued plus digit outside an argument adds", "(( meta.a+0 ))", "5"},
		{"spaced plus outside an argument adds", "(( meta.a + 0 ))", "5"},
		{"glued plus digit inside parentheses adds", "(( grab (meta.n+1) ))", "5"},
	}
	for _, mode := range slashModes {
		for _, tc := range cases {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				d, err := evalSlashDoc(t, mode.opts, plusGluedDoc+"result: "+tc.expr+"\n")
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				got, err := d.Get("result")
				if err != nil {
					t.Fatalf("failed to read result: %v", err)
				}
				if fmt.Sprint(got) != tc.want {
					t.Fatalf("result = %q (%T), want %q", fmt.Sprint(got), got, tc.want)
				}
			})
		}
	}
}

// TestPlusGluedArgumentMissingKeyFails pins that a glued '+' in an
// argument names a key and nothing else, so a document without that
// key fails the merge, as it does in spruce, rather than adding.
func TestPlusGluedArgumentMissingKeyFails(t *testing.T) {
	for _, mode := range slashModes {
		t.Run(mode.name, func(t *testing.T) {
			_, err := evalSlashDoc(t, mode.opts, plusGluedDoc+"result: (( grab meta.n+1 ))\n")
			if err == nil {
				t.Fatal("expected an error for the missing key meta.n+1, got none")
			}
			if !strings.Contains(err.Error(), "meta.n+1") {
				t.Fatalf("error does not name the key meta.n+1: %v", err)
			}
		})
	}
}

// TestPlusGluedArgumentDependencyOrdering pins that the dependency graph
// orders an operator behind the operator its glued key reads. a1 sorts
// before meta, and meta.__nl+0 is itself a grab, so a1 gets the text only
// when the graph sees meta.__nl+0 as one reference. The parallel
// scheduler gets several runs because ordering mistakes show up only
// some of the time.
func TestPlusGluedArgumentDependencyOrdering(t *testing.T) {
	const doc = `
a1: (( concat meta.__nl+0 meta.__vaultified.ca+certificate ))
base:
  pem: "PEM\n"
  cert: CERT
meta:
  __nl+0: (( grab base.pem ))
  __vaultified:
    ca+certificate: (( grab base.cert ))
`
	for _, mode := range slashModes {
		runs := 1
		if mode.name == "parallel" {
			runs = 20
		}
		t.Run(mode.name, func(t *testing.T) {
			for run := 0; run < runs; run++ {
				d, err := evalSlashDoc(t, mode.opts, doc)
				if err != nil {
					t.Fatalf("run %d: unexpected error: %v", run, err)
				}
				got, err := d.Get("a1")
				if err != nil {
					t.Fatalf("run %d: failed to read a1: %v", run, err)
				}
				if got != "PEM\nCERT" {
					t.Fatalf("run %d: a1 = %q, want %q", run, got, "PEM\nCERT")
				}
			}
		})
	}
}
