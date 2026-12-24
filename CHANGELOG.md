# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.49.3] - 2026-12-24

This patch release updates dependencies and fixes how graft reads a `+` glued inside an operator's argument. The old reading stopped Genesis merges that vaultify a multi-line CredHub string.

### Changed

- Dependencies move to their latest minor and patch releases, including the AWS SDK for Go v2, `golang.org/x/crypto` 0.62.0, and `github.com/dlclark/regexp2/v2` 2.16.2. `github.com/spf13/pflag` stays at 1.0.10 for the reason given under 1.49.2.

- With the newer `regexp2`, a `(( split ))` pattern can use `\p{^L}`, `\p{Any}`, and inline options such as `(?i)` in the branches of a conditional. graft used to reject all three with "invalid PCRE regex pattern".

### Fixed

- In an operator's argument, a path with a `+` glued between it and a number now reads as one key, the way spruce reads it, so `(( concat meta.__nl+0 meta.__vaultified.ca+certificate ))` reads the keys `__nl+0` and `ca+certificate`. Genesis writes that shape when it vaultifies a multi-line string that holds a CredHub reference, such as a PEM followed by `((ca.certificate))`, and graft used to fail the whole merge with exit code 2, reporting "expected '))' at end of operator expression". A lone `(( grab meta.a+0 ))` used to add 0 to `meta.a` and return that value instead of the key's. A name glued after a `+` at the start of a path joins it too, so `(( grab x+certificate ))` reads the key `x+certificate`. Outside an argument nothing changes, so `(( meta.count+1 ))` and `(( grab (meta.count+1) ))` still add 1, and a spaced `+`, as in `(( grab meta.count + 1 ))`, still adds wherever it appears. If you used a glued `+` after an argument to add, as in `(( grab meta.count+1 ))`, that now reads the key `count+1`, so add a space before the `+`.

## [1.49.2] - 2026-12-10

This release moves the build to Go 1.27.5 with updated dependencies and changes no behavior.

### Changed

- Release binaries and the container image are now built with Go 1.27.5, the current patch release, instead of 1.27.3.

- The module's `go` directive moves from 1.27.3 to 1.27.5, so `go install` and library consumers now need Go 1.27.5 or newer.

- Dependencies move to their latest minor and patch releases, including `golang.org/x/crypto` 0.61.0 and `golang.org/x/net` 0.65.0. `github.com/spf13/pflag` stays at 1.0.10, because 1.1.0 adds `[=true|false]` after every boolean flag in `--help` output and offers no way to turn it off. Staying on 1.0.10 keeps graft's help text unchanged.

## [1.49.1] - 2026-11-16

This patch release fixes `(( vault ))` reads through the `WithVault` and `WithVaultTarget` backends against KV v2 mounts, which have failed with "secret not found" since v1.31.0. Merge output is unchanged, and the CLI's environment-configured reader behaves as before.

### Fixed

- A `(( vault ))` read through the `WithVault` or `WithVaultTarget` backend now works against a KV v2 mount. Before, the backend sent the logical path to Vault as it was written and never added the mount's `data/` segment, so every read from a KV v2 mount failed with "secret not found". This bug dates from v1.31.0, when `WithVault` was added. The backend now asks `sys/internal/ui/mounts/<path>` which mount serves a secret and which KV version it speaks, the same way the environment-configured reader always has, and both readers now share one implementation so they can't drift apart again. Each target keeps its own mount cache, so two Vaults with the same mount name on different KV versions don't answer for each other. A path that already spells out `data/` is left alone, and graft never reads `sys/mounts`, which a token scoped to its own secret paths usually can't.

- When graft can't look up a mount's KV version, such as when the token's policy denies the lookup, it still reads the secret as KV v1, as before. If that read then finds nothing, the error now says so. The vault operator reports `secret <path>:<key> (mount "<mount>": KV version undetected, read as KV v1) not found`, which still starts with `secret ` and ends with ` not found` for Genesis. A library caller that calls the backend's `Get` directly sees the same explanation in front of the usual not-found error, and `errors.Is` with `graft.ErrBackendNotFound` still matches it. graft remembers that fallback only when Vault refused the lookup. If the lookup failed because Vault was unreachable or answered with a server error, graft asks again on the next read, so a long-running process doesn't keep reading a KV v2 mount as KV v1 after a passing outage.

## [1.49.0] - 2026-11-16

This release lets graft trust a Vault server whose certificate comes from a private CA. You can give the CA to the library through `VaultConfig`, or to the CLI through the same `VAULT_CACERT` and `VAULT_CAPATH` variables the Vault CLI reads. Merge output is unchanged.

### Added

- `VaultConfig` has three new fields for a Vault whose certificate comes from a private CA. `CACert` is the path of a PEM file and `CAPath` is a directory of PEM files that graft walks recursively, and both are expanded with `os.ExpandEnv` like `Address`. `CACertBytes` holds the PEM content itself. The certificates from the first one set, in the order `CACert`, `CACertBytes`, `CAPath`, replace the system roots, so graft trusts only them. When none is set, graft keeps using the system roots as before, and `SkipVerify` still wins when it is set along with a CA.

- The environment-configured Vault client now honors `VAULT_CACERT` and `VAULT_CAPATH` the way the Vault CLI does, and a named target honors `VAULT_<TARGET>_CACERT` and `VAULT_<TARGET>_CAPATH`. A variable that is set but empty counts as unset. If you already export `VAULT_CACERT` for the Vault CLI, graft now uses it too, where it used to ignore it. `WithVault` reads only its `VaultConfig` fields and never these variables.

- A CA that can't be loaded now fails loudly when graft builds the Vault client, before any request goes out. That covers a path that can't be read, PEM with no certificate in it, and a `CAPath` directory with no files, and graft never falls back to the system roots or to unverified TLS. The error matches `graft.ErrVaultCA` with `errors.Is`, and `errors.As` gives a `*graft.VaultCAError` that names the setting and the path but never repeats what the file holds.

## [1.48.1] - 2026-11-15

This patch release fixes one silent wrong result in merge output. A map key that is the literal string `"<<"` used to lose its quotes, so feeding graft's output back into graft turned it into a merge key. Nothing else changes, but the fix makes graft's output bytes differ from spruce's for that one key.

### Fixed

- A literal `"<<"` key now keeps its quotes on output, so a second read no longer treats it as a merge key. Before, graft wrote the key bare, and reading that output back either merged the value into its parent map or failed with "map merge requires map or sequence of maps". spruce writes this key bare, so this is a deliberate difference in output bytes.

## [1.48.0] - 2026-11-13

This release adds two things to `pkg/yaml` that a program needs in order to edit and compare YAML files without importing goccy. It adds `yaml.Document`, which changes a value in a file and leaves every other byte alone, and `yaml.Diff`, which compares two inputs the way `graft diff` does. It also adds Context variants of eight `Engine` methods, so a caller can cancel a parse, a comparison, or an output step. The release closes several defects in the decoder and the evaluator as well, and some of those change output or turn a silent wrong result into an error, so please read the Changed and Fixed sections before you upgrade.

### Added

- `yaml.Document`, with `ParseDocument`, `Bytes`, `Get`, `Editable`, `Set`, and `Delete`, holds a YAML file as the bytes it was read from. An edit changes only the bytes it names, so comments, blank lines, quoting, indentation, and line breaks everywhere else stay as written. A path uses graft's cursor syntax, such as `jobs.name=web.port`. `Set` replaces one scalar, keeps the quoting of its slot, and takes a string, a bool, any Go integer or float, or nil. It also replaces the body of a literal or folded block scalar, within the rules of the scalar's chomping indicator. `Delete` removes one mapping entry or sequence item along with its own comment lines. Both parse the edited text again and refuse unless nothing else in the document changed, and a refusal leaves the bytes as they were. A refusal is a `*yaml.DocumentError` whose `Unwrap` returns `ErrPathNotFound`, `ErrInvalidPath`, `ErrAmbiguousPath`, or `ErrUnsupportedEdit`, and its text never quotes the input. Version 1 never adds a key or reformats a file, and it refuses carriage returns and tabs on a line an edit touches. `Set` also refuses tagged and anchored values, and `Delete` refuses an anchor that an alias still needs.

- `yaml.Diff` compares two YAML or JSON inputs, each of which may hold several documents, with the engine that `graft diff` uses. It takes a `DiffOptions`, whose `IgnoreOrderChanges` leaves out changes that only reorder a list or the named Kubernetes resources of a stream. It returns a `DiffReport` whose `Changes` method lists each `Change` with its document index, a path in the cursor syntax, a `ChangeKind`, and the nodes on either side. A `Document` reads each path as the value the change is about, and a path for a name the syntax can't spell has a segment that starts with `]`, so `Document` refuses it with `ErrInvalidPath`. `Empty` says whether the inputs differ, and `Write` prints the report as `graft diff` prints it, in the style a `ReportStyle` gives. Comments and scalar styles don't count as changes. `Diff` reads YAML and JSON and never TOML. A parse failure comes back as a `*yaml.DecodeError`, and inputs that can't be compared come back as a `*yaml.DiffError`.

- `Engine` has eight new methods that take a context, which are `ParseYAMLContext`, `ParseJSONContext`, `ParseFileContext`, `ParseReaderContext`, `DiffContext`, `ToYAMLContext`, `ToJSONContext`, and `ToJSONIndentContext`. A canceled context stops the call with an error that wraps `ctx.Err()`, and a nil context counts as `context.Background()`. The plain methods now call these with `context.Background()`. Evaluation stops between operators in both the sequential and the parallel mode, and an operator that is already running finishes first.

- `Expr.WrittenPath()` returns a reference path as it was written, with each `$NAME` still in place of its value.

### Changed

- Decoding now refuses a key that two struct fields read when one of them has an `UnmarshalYAML` method, where it used to skip the hook without a word. A present key with a null value counts as read. A hooked map with pointer keys refuses two equal non-nil pointees, and under `OnDuplicateKey` it refuses a folded repeat of a non-nil pointer key. It treats `-0.0` and `0.0` as the same key. Every one of these is an error, and no value is lost.

- `$NAME` in a reference path is now replaced with the variable's value when graft parses the operator, so the dependency order sees the real path. Before, the value went in when the operator ran. This is a deliberate difference from spruce, which orders operators from the path as written, and a template whose reader sorts before the value it reads now gets the value. A value that starts with `$` is not expanded a second time.

- The `Engine` interface has eight new methods, so a type outside graft that implements it must add them. `NewEngine` only ever returns `*DefaultEngine`, which has them.

- An inline-map decode error now names the first bad value by position in the document, where it used to name the first by struct field order, and so it is the same on every run.

- `Engine.Evaluate` now removes the keys that operators prune from the caller's `Document` in place, and it first does to the document's lists what a merge of that document alone does. An array marker such as `(( append ))` now acts as it does in `Merge`, and a `(( prune ))` entry in a list is removed. It used to leave a `(( prune ))` list entry and an array marker in the output as text. A document whose map or list holds itself now gets the cycle error that `Merge` gives. A caller that needs the document as it was should pass `doc.Clone()`.

- `flatten`, `shuffle`, and `join` now wait for every operator under the path they read, so they see evaluated values and no operator text. A list that reads itself, as in `l: [1, (( shuffle l ))]`, is now a cycle error in both modes. spruce accepts it and leaves operator text in the result, so this is a deliberate difference.

- `concat` now refuses a map or a list as an argument. A map or a list that comes from an environment variable still prints, as it does in spruce.

- `||` no longer falls back when its left side is an unknown operator, because an unknown operator is not a reason to fall back. An unset variable before `||` falls through to the next operand, so `(( $UNSET || "fb" ))` gives `fb`, `(( $UNSET || nope ))` now fails, and a chain moves on to the next operand. Before, the bare form gave an empty string.

- An undefined alias in a merge list now fails with goccy's error. Before, it was ignored and the run exited with code 0.

- No hook runs under an inline struct that goccy zeroes. The type error that 1.47.0 gave for a value that didn't fit the shadowed field is gone, and the result is the one goccy keeps.

- `ips` over its own ancestor now reports a cycle error, where it used to report an IP or CIDR error.

- In parallel mode, operators now receive canonical paths in `Dependencies`. A custom operator that compared paths written by name now waits for the operators it depends on.

- `stringify`, `grab`, and `join` of a map now leave out the keys queued for pruning. That covers a `prune` with no earlier value, a `prune` over an earlier value, a `||` that falls back to `prune`, and a key given to `--prune`. spruce prints `null` or the earlier value for these keys in `stringify`, so this is a deliberate difference.

- Every `(( prune ))` entry in a list that `prepend`, `append`, `insert`, or `replace` adds is now dropped, and every other entry stays. So `[(( prepend )), (( prune )), a, (( prune )), b]` onto `[z]` gives `[a, b, z]`. spruce loses an entry here and puts a `null` in its place, so this is a deliberate difference. A keyed insert such as `(( insert after name z ))` that holds prune entries now works too, where spruce and 1.47.0 fail with an error.

- A list entry that only starts with `(( prune ))`, such as `"(( prune )) x"`, now merges as spruce merges it. When it lines up with an original entry, it prunes that entry. 1.47.0 did that under an explicit `(( inline ))` marker but kept the string under the default list merge. When it falls past the end of the original list, it stays as a string, where 1.47.0 dropped it or replaced it.

- Any tag on a mapping now unwraps when the mapping is decoded into a struct or a map. So `!!set {a: null}` into a struct succeeds where it used to fail with "tag was used where mapping is expected".

### Fixed

- A grab of its own ancestor used to hang, and it is now an error. A grab of an ancestor that is nested inside another operator's value gives the same recoverable cycle error.

- A `? !!merge <<` key and a `!!str <<` key now parse. The first merges as a merge key, and the second is an ordinary key named `<<`.

- `NewDocument`, `NewDocumentFromInterface`, and `Set` now accept typed Go slices and maps, such as a `[]string` or a `map[string][]string`, and they copy them. `NewDocumentFromInterface` now also takes a typed root map with string keys, such as `map[string][]string`.

- A hook under a key that a later key replaces no longer runs, so a hook fills only an entry that survives in the result.

- A pointer map key under a hook used to land on a nil key, and it now lands on its real key. A folded repeat is now last-wins. Keys that read alike but differ, such as `null` and `"null"`, or `1` and `"1"`, keep separate entries. NaN keys get one entry each, on the plain route too. In a pointer map, `"null": a` beside `null: b` keeps both entries.

- `-1` on a line of its own now merges as the number -1. 1.47.0 gave the string `"-1"`, and spruce agrees with the new value.

- In parallel mode, operator text no longer leaks into the output when `flatten`, `shuffle`, `join`, `stringify`, `inject`, `cartesian-product`, or `ips` read under a named list entry such as `jobs.web`.

- `(( $UNSET || (( prune )) ))` and `(( nope || (( prune )) ))` used to panic. They now prune the key.

- `calc` looked up a sibling wrongly under a bare `||` and gave a wrong value. It now gives the right one.

- `graft diff` and `yaml.Diff` used to treat a bool, null, or int key and the string spelled the same way as one key, such as `true` and `"true"`, so a change to one of them could be reported against the other. They now pair keys by text and YAML type first, then pair a leftover key by text alone when exactly one key on each side has that text. So `true` and `"true"` in one map stay separate, and a JSON `{"1": "a"}` still diffs clean against the YAML `1: a`.

## [1.47.0] - 2026-11-10

This release adds the pieces of goccy's API that a program needs in order to move to `pkg/yaml` without importing goccy. It adds indent options, an ordered map type, a streaming encoder and decoder, and the `Unmarshaler` hook. The hook changes what happens for types that already have an `UnmarshalYAML(*yaml.Node) error` method, so please read the Changed section before you upgrade. Merge output doesn't change, so templates and the `graft` command give the same results as on 1.46.0.

### Added

- `yaml.EncodeOptions` now has `Indent` and `IndentSequence`. `Indent` sets how many columns a nested mapping, and a block scalar's content, sits past its parent key. The zero value means 2, 2 through 9 are accepted, and any other value is an error. `IndentSequence` indents a sequence under a mapping key, and a root sequence, by `Indent` columns, as goccy's `IndentSequence(true)` does.

- `yaml.MapSlice` and `yaml.MapItem` let `Marshal` write a mapping with its items in their own order, at any depth, whatever the key order says. A key that is a collection is refused, and so are two items whose keys write the same text. `Unmarshal` into a `MapSlice` is refused with an explicit error, because the type is for encoding only.

- `yaml.Encoder`, with `NewEncoder`, `NewEncoderWith`, `Encode`, and `Close`, writes a stream of documents with a `---` line before each document after the first. Each document has the bytes `MarshalWith` gives for the same value.

- `yaml.Decoder`, with `NewDecoder`, `NewDecoderWith`, and `Decode`, reads a stream of documents one at a time and returns `io.EOF` at the end. Only a framing error ends the stream, and the error stays latched. A framing error is a reader error, invalid UTF-16 after a byte order mark, or content after a `...` with no `---`. Any other error, such as a repeated key, a type mismatch, a bad merge, or an error that a hook returns, fails only its own document, and the next `Decode` moves on to the next one. Positions in errors, in duplicate-key reports, and in the `Node` lines a hook reads count from the start of the stream. A document that holds only comments, directives, or markers is skipped, and so is the empty document after a final `---`. An alias can't point at an anchor in an earlier document, because YAML scopes an anchor to its own document. goccy and yaml.v3 allow it.

- `yaml.Unmarshaler` is the interface of a type with an `UnmarshalYAML(*yaml.Node) error` method. `Node.Decode`, `Unmarshal`, `UnmarshalWith`, and `Decoder.Decode` call the method with the node that holds the value, so a type can read the node's line, column, and tag, and decode itself in its own way. A null never reaches the method, whether it has no tag or the tag `!!null`, as in yaml.v3.

- `yaml.DecodeError` now has an `Unwrap` method, so the error that a hook returns stays reachable with `errors.Is` and `errors.As`. The message never prints that error.

- The page "Coming from goccy" in the library guide lists what changes for a program that moves from goccy's `go-yaml`, and maps each goccy call to its graft counterpart.

### Changed

- A type that already has an `UnmarshalYAML(*yaml.Node) error` method now has it called by `Node.Decode`, `Unmarshal`, `UnmarshalWith`, and `Decoder.Decode`.

- A type that implements `yaml.Unmarshaler` and is used as a map key is now refused with an error. So is one used as a named `,inline` field, which 1.46.0 accepted and decoded without calling the method.

- When a struct has a named field that implements the hook and also an `,inline` map or a self-decoding inline field, the inline part no longer sees the hook field's key. This matches yaml.v3.

- A target that reaches an `Unmarshaler` is decoded by a second route that parses the document once more, so hook targets cost a little more to decode. Targets without a hook are unchanged.

- The goccy hook forms, which are `BytesUnmarshaler`, `InterfaceUnmarshaler`, `NodeUnmarshaler`, and the variants that take a context, still run. When a target holds no `Unmarshaler`, a `BytesUnmarshaler` still receives the source text of its value, without its comments. When the target also reaches an `Unmarshaler`, the target takes the second route, and the `BytesUnmarshaler` now receives flow-style text instead, as it already did under `Node.Decode`. That text keeps every value but not the layout, so code that reads the layout of those bytes can behave differently once we add an `Unmarshaler` beside it. `Unmarshaler` is the supported hook, and a major release may stop calling the others.

## [1.46.0] - 2026-11-06

This release closes the items that 1.44.0 through 1.45.2 left parked. Environment variable values and `<<` merge keys now decode the way spruce decodes them, and both change merge output for existing templates, so please read the Changed section before you upgrade. A grab now waits for the operators it reads, and when it still can't get a finished value, it fails with an error that matches `graft.ErrNotEvaluated` instead of returning raw operator text. Digit-led names and exponent-form arguments now read the way spruce reads them, a `/` after `op@target` now begins a reference as it already did after a plain operator name, and an empty path segment now fails with one clear error, where spruce silently drops it. The `--trace-path` flag now accepts the `$.` anchor and bracket indexes, and `--prune` and `--cherry-pick` now accept bracket indexes. Loop bodies no longer leak internal names into errors or output, and `graft.NewLiteral` now copies typed containers as well as untyped ones.

### Security

- graft now builds with `golang.org/x/net` 0.62.0, which fixes CVE-2026-78661, a denial of service in its HTML parser. graft reaches the module only through the Vault client's HTTP/2 transport, and it never parses HTML, but the fixed version keeps the binary clear of the report.

### Added

- A custom operator can implement the new `SoftDependent` interface to name paths whose operators it should run after when it can. Each path stands for every operator at or under it, and every operator that names the same path shares one node in the graph, so many grabs of a map with many operators in it still sort quickly. Graft orders the operator after them only when that would not close a cycle, so a soft dependency never turns a document that evaluates into a cycle error.

- `graft.ErrNotEvaluated` matches, with `errors.Is`, the error a grab returns when its value holds an operator that hasn't run yet, so library code can tell that failure apart from every other without an internal import.

- `graft.OperatorCalls` and `graft.OperatorCallNames` report each operator call that the parser finds in an expression, along with its name and where it ends, as `graft.CallSpan` values. The loop rewrite uses them to leave operator names and `defer` arguments alone.

### Changed

- `BuildDependencyGraph` and `BuildEvalPlan` now report soft dependencies, which are the waits a grab adds for the operators under the path it reads, along with the paths a `SoftDependent` operator names. A soft dependency appears wherever the sort honored it, so a grab can list more dependencies than before and a plan can hold more waves. With `(( grab meta[k] ))` and an operator computing `k`, the grab now depends on `k` and on every operator under `meta` that sorts before it, and the plan puts it in a later wave than those. `Dependencies`, `Dependents`, `TopologicalSort`, `DetectCycles`, and `ToDOT` all show the same edges. The graph keeps each soft path once and writes its edges out only for the paths a caller asks about, so building the graph and the plan, and checking a plan in `EvaluateParallel`, cost about what they did before.

- The value of an environment variable now decodes as YAML the way spruce decodes it, wherever an expression reads one, as in `(( grab $FOO ))`, `(( concat "x-" $FOO ))`, and `(( grab $FOO || "dflt" ))`. graft uses the decoded value unless it is a string, and it keeps the text as it was when the value decodes to a string or doesn't decode at all. This changes merge output for existing templates. `PORT=8080` now merges as the integer 8080 instead of the string `"8080"`, and `ZIP=01234` now merges as the integer 668, because a leading zero makes the number octal. A value of `yes`, `off`, or `~` gives a boolean or null, `a: b` gives a map, and `[a, b]` gives a list, which `concat` prints as `[a b]`, as spruce does. Before, graft decoded only `true`, `false`, `null`, and a value that started with `{`, `[`, or `-`. `(( raw_env $PORT ))` still gives the string, so a template that needs the text can switch to it. Only the first document in a value counts, and a value whose aliases would expand past the merge's node limit stays the text it was. `y`, `n`, and a few number spellings still differ from spruce, as the known gaps record.

- `join` and `concat` now print an environment variable's decoded value whole, the way spruce prints it, both when the variable is an argument of its own and when it gives the value of a `||` chain. With `LIST='[a, b]'`, `(( join "," $LIST ))` gives `[a b]` instead of `a,b`, a map value gives `map[a:b]`, and a null value gives `<nil>` instead of nothing. A list or map reached through a reference is still joined element by element.

- `(( awssecret "path?key=k" ))` and `(( awsparam "path?key=k" ))` now read the secret through the same YAML layer a merge uses, with spruce's rules. A plain `yes` in the subkey now gives `true`, `010` gives `8`, only the first document counts, and the merge's alias limits apply. A secret that isn't a map, or doesn't decode, now fails with an error that names no part of the secret, where before the error quoted the start of it. A null or empty secret now reports the key as missing.

- A `<<` merge key now merges the way spruce merges it, in every document graft reads and in every `pkg/yaml` target that decodes to values. This changes merge output for existing templates. When the value of `<<` is a list of maps, the first map now wins, so with `b: &b {k: 1}` and `o: &o {k: 9}`, the mapping `m: {<<: [*b, *o]}` now merges as `k: 1` where it gave `k: 9`. A key written after the `<<` still wins over a merged value, and a merged value still wins over a key written before the `<<`. A second `<<` key in a mapping is now a second merge that writes over the first, where graft used to fail with "mapping key already defined". A merge key written after the explicit key indicator, as `? <<` with its value on the next line, now merges too, where graft read it as a plain key named `<<`, and a quoted `"<<"` or `'<<'` is still an ordinary key. A `<<` whose value is neither a map nor a list of maps, or is an alias to a list, now fails with spruce's message, "map merge requires map or sequence of maps as the value", at the line of the `<<`, and the error quotes no value. Before, graft gave a different message for a scalar and accepted an alias to a list. An environment variable whose value holds a merge key decodes the same way. A `pkg/yaml.Node` still holds each `<<` and its value as written, and `Node.Decode` merges. With `OnDuplicateKey` set, a `Node` still holds the merge keys of one mapping as one `<<`, and its list now names the later key's sources first, so a decode of the `Node` reads the same values as a decode of the text. When one of those `<<` keys has a value no merge takes, such as an alias to a list, the `Node` keeps every `<<` as written, so `Node.Decode` fails with the same error at the same line as the text.

- `(( nats ... ))` now decodes a multi-line KV value, and a YAML or JSON object, through the same YAML layer a merge uses. A plain `yes` in such a value now gives `true` where it gave the string `yes`, and the merge's alias limits apply. When an object with a YAML or JSON content type doesn't decode, the error still names the object, but it no longer quotes the data. A single-line KV value still comes back as its string.

- The documentation for `graft.NewLiteral` and the library guide now say that the error scrub withholds literal text of three or more characters only. An error can still quote literal text of one or two characters, because text that short turns up in too many ordinary messages to withhold. The code is unchanged.

### Fixed

- `graft.NewLiteral` now copies typed containers, such as a `[]string`, a `map[string][]string`, a `[][]string`, a fixed-size array, and a pointer to one of these, along with the maps and lists of `interface{}` it already copied. Before, a change to the original after the call showed through in the merge output. A copy keeps its type, a nil container stays nil, and an empty one stays empty. A struct, and a pointer to a struct or a scalar, is still shared with the original. `Clone`, and the copies the engine makes of a literal, now copy typed containers in the same way, where before they shared them with the original.

- A `- ` inside a flow collection now fails to parse, as it does in spruce, with an error that names the line and column of the dash and says that a block sequence entry cannot appear inside a flow collection. Before, graft read `a: [x,` followed by a line `- w]` as a list holding `x` and a nested list, and it gave goccy's errors for the same dash in a flow mapping. A plain scalar that continues onto such a line, as in `a: {b: [x` followed by `- w]}`, fails with the same error, where spruce reads the string `x - w`. The known gaps record that difference. A dash with no blank after it, as in `[-]` or `[x, -w]`, is still text.

- With `--go-patch`, an op whose value is written as `~`, `Null`, or `NULL` now sets its path to null, as it does in spruce, and so does an anchored `~` or an alias to one. Before, graft reported "Missing value" for it. A value written as `null`, an empty value, and a value tagged `!!null` still fail with "Missing value", as they do in spruce, because spruce's YAML library leaves those unset. A `remove` op with `value: ~` now fails with "Cannot specify value", as in spruce.

- The error for a node with two tags, as in `a:\n  b: !x !y`, now names the line of the second tag, counted from 1. Before, it named the line above, as spruce does, and named no line at all when the tags sat on the first line. The error still quotes no value.

- An environment variable that holds a dash followed by a tab inside a flow collection, as in `[-<TAB>a]` or `{a: -<TAB>b}`, now keeps its text, as it does in spruce. Before, it decoded to a nested list.

- The errors from `(( ips ... ))` no longer quote the address, the CIDR, or the numbers in the call. They name the path and the problem, as "first argument must be a valid IP or CIDR", "start index exceeds size of subnet", and "start index and count would exceed size of subnet". Before, the text the graft CLI printed held the value, which can come from an environment variable or a secret.

- `(( stringify $V ))` of an environment variable too big for a 64-bit integer, such as `9223372036854775808`, now gives the bare number, as spruce does. Before, it gave a literal block holding the number. A number that size written in the document still stringifies to a literal block, as in spruce.

- The debugger no longer turns a plain `yes` into the string `"yes"` when it wraps a session's deferred paths. It now reads each document it rewrites the way a merge reads it, so `enabled: yes` stays a boolean in the merge that follows, and an alias-heavy document fails rather than expanding.

- A grab through a bracket now waits for the key and for the path the key names, in both evaluator modes. With `k: x`, the line `(( grab tgt[k] ))` runs after `k` and after any operator at `tgt.x`, and `(( grab $[k] ))` does the same at the root. When an operator computes the key, the grab also runs after the operators under the path before the bracket, unless that would close a cycle, so sibling grabs that point into the same map still evaluate. Before, the grab could run first and fail with "unable to resolve", or return the target's operator text as its value.

- Every grab now waits for the operators under the path it reads, unless that would close a cycle, so the value it hands on holds their values. That matters for a grab nested in another call, as in `(( join "," (grab meta.list) ))`, which used to join the text of any entry whose operator hadn't run, and for a grab of two or more paths, which used to copy that text into its list.

- A grab whose value holds an operator that is scheduled and has not run yet, where graft can't order the grab after it, now fails. The error names the target's path inside the path error for the grab and quotes no value. Before, the grab returned the operator text, as spruce does. A grab nested in another call checks its whole value, and that includes a list or map it reaches through another grab's value. The check uses the evaluator's record of the operators that have not run, so the output of `(( defer ))`, a quoted string that holds `((`, and a literal whose text holds `((` are still grabbed as data. A `||` fallback doesn't hide the error. A grab nested in a call under its own target, as in `meta.c: (( join "," (grab meta) ))`, finds the call itself in the value and now fails, where it used to put the operator text of the map's entries into the result. A grab of a computed path with no bracket key, such as `(( grab (concat "meta." k) ))`, has no edge to its target, so the two evaluators can now disagree on it. The sequential evaluator resolves it when the target sorts first, while the parallel evaluator, which runs both in one wave, reports this error.

- An operator nested in another call names its path once when it fails. Before, the nested call's path error and the outer call's both named it, as in `$.a: nested operator grab failed: $.a: ...`.

- A `/` right after an operator name that carries a `:modifier` or an `@target` now begins a reference, as it already did after a plain operator name, so `(( grab:nocache /b ))`, `(( vault@prod /b ))`, and `(( vault:nocache@prod /b ))` read the key `/b`. Before, the modifier or target name counted as a left operand, so the `/` divided it and the call failed with "no arguments specified" or "requires at least one argument". Inside a loop, a modifier or target name is no longer taken for the loop variable, so a loop over `prod` leaves `vault@prod` alone. Spruce has no modifiers or targets and leaves these expressions in the output unevaluated.

- A reference path with an empty segment now fails with one error that says so, as in `(( grab meta..a ))`, `(( grab $..list ))`, and `(( grab .meta ))`, wherever a reference can sit. The message gives the position of the dot that makes the empty segment and quotes none of the path. Before, `meta..a` and `.meta` failed with "unexpected token", `$..list` failed with the error that says a path must follow the `$`, and `.5abc` read the key `abc`. Spruce drops the empty segment and reads the path without it, which graft refuses on purpose because a doubled dot is almost always a typo. A single trailing `.`, as in `(( grab meta. ))`, still reads `meta`.

- A number in exponent form that stands as a whole operator argument is now a reference, as spruce reads it, so `(( grab 1e5 ))` reads the key `1e5`, and `(( concat "a" 1e5 "b" ))` puts that key's value between the strings. The same holds for `1E5`, `1e+5`, `1e-5`, and a glued `-1e5`, and on either side of an argument's `||`. A `-` glued in front of a digit-led name is part of the key too, so `(( grab -3abc ))` and `(( concat "x" -3em ))` each read one key where they used to fail with "no arguments specified". Likewise `(( grab missing || 1e5 ))` now reads the key `1e5` where it used to give the number 100000. A fraction with an exponent splits at its dot, so `(( grab 1.5e3 ))` reads the key `5e3` inside `1`. Before, graft read each of these as a number and returned it. Where the number is an operand it stays a number, as in `(( 1e5 * 2 ))`, `(( grab 1e5 + 1 ))`, `(( concat "a" (1e5 * 2) ))`, and the function-style `(( grab(1e5) ))`.

- A run that starts with a digit but isn't purely a number is now one key, the way spruce reads it, so `(( grab 3em ))`, `(( grab 1e ))`, `(( grab 3abc ))`, `(( grab 2e5x ))`, and `(( grab 1e5a ))` each read a single key. Before, graft took an `e` as an exponent even with no digit after it, so `3em` and `1e` failed with "invalid float", and it split `3abc` into the number 3 and the key `abc`. A name segment after a number now makes a path too, so `(( grab 1e5.x ))` reads the key `x` inside `1e5` where it used to fail to parse. The same rule holds for a segment after a `.`, so `(( grab m.3x ))` reads the key `3x` inside `m` and `(( grab m.3e5 ))` reads the key `3e5`, where graft used to stop the path at the `3`. A `-` right after a number is still subtraction, so `(( 3-1 ))` and `(( 2e5-1 ))` keep their values. Inside a loop, a variable whose name ends such a key, such as `svc` in `3svc`, is no longer rewritten there.

- A `$NAME` node in an operator path is now replaced by the variable's value for a name of any length, so `(( grab mm.$X ))` reads `mm.foo` when `X=foo`. Before, a one-letter name was skipped and the lookup failed with "could not be found". `(( inject mm.$QQ ))` and `(( keys mm.$Q ))` expand variables the way `grab` does, where `inject` used to expand them only after a `||`. A variable that is unset or empty still leaves the literal `$NAME` in the path, which differs from spruce and is recorded in the known gaps. This change touches only the variable name in a path and leaves the decoding of a variable's value alone.

- `--trace-path` now accepts the `$.` root anchor and bracket indexes, so `--trace-path '$.database.host'` finds the history that `--trace-path database.host` finds. Before, the anchored spelling reported "No history found".

- `--prune` and `--cherry-pick` now read a bracket index the way spruce does, so `list[0]`, `jobs[1]`, `jobs[0].k`, `jobs.[0].k`, and `jobs[b]` mean what the dotted spelling means. Before, `--prune` silently removed nothing and `--cherry-pick` failed with "key not found". A `field=value` bracket such as `jobs[name=b]` behaves as before, and fails in `--cherry-pick` in spruce too.

- `--cherry-pick jobs.0.k` now prints a list with `k: 1` as its one entry, as spruce does, where it printed a map keyed `"0"`. This holds for a name in place of the index, for several picks inside one list, and for a pick that goes below an entry another pick took whole. Two picks inside the same entry give one merged entry, where spruce prints two.

- A loop variable named after an operator, such as `join`, `keys`, or `type`, no longer breaks the operator in a loop body. Inside `for join in names`, `(( join ", " join ))` now joins the current element, where it used to pass through as raw text naming an internal path. Where the name opens an operator call, it stays the operator, so `(( type "x" ))` calls `type`. Everywhere else it reads the loop variable, and that includes `(( grab type ))`, `(( type == "a" ? "yes" : "no" ))`, and `(( type || "z" ))`.

- A loop variable inside the quoted expression of a `calc` in a loop body now reads the current element, as it already did in a loop header. Inside `for i in range 1 3`, `(( calc "pow(2, i)" ))` gives 2, 4, and 8. Before, the body failed with "does not support named variables", or read a top-level `i` when the document had one.

- An error from an expression in a loop body, in either evaluator mode, now names the path as the user wrote it, such as `svc.missing`, and a dependency cycle through a loop body shows each operator as written. Before, the message named the internal `__graft_loop` path that holds the binding. `errors.Is` and `errors.As` match the same errors as before.

- `defer` in a loop body now writes its expression as the user wrote it, so `(( defer grab svc.ip ))` writes `(( grab svc.ip ))`, the same text it writes outside a loop. Before, it wrote the internal `__graft_loop` path, which a later merge can't read. A `defer` inside another operator, as in `(( concat svc.name (defer grab svc.ip) ))`, keeps its text too.

- Loop body text that stays a string in the output, such as a lone `(( svc ))`, `big-(( grab i ))`, or an expression the parser can't read, now comes out as the user wrote it. Before, it held the internal `__graft_loop` path.

- `merge --history`, `--trace-path`, `--show-changes`, and `--changes-only` no longer list a loop's internal bindings as removed paths, and they show loop body expressions as the user wrote them. The `-T` trace leaves out the bindings in the same way.

- `errors.As` on an error from a loop body now hands out a `tree.TypeMismatchError` or `tree.NotFoundError` whose `Path` segments start at the loop variable. Any other typed error it finds there has the prefix taken out of its exported fields.

## [1.45.2] - 2026-11-05

This release closes the reference-path corner cases that 1.45.1 left open, so `$.` root paths, a leading `/`, and an exponent number before a `/` now read the way spruce reads them. Loop bodies find the loop variable with the expression lexer itself, so a reference inside a loop reads the same way it does anywhere else in the document. Every operator now treats a value from `graft.NewLiteral` as data and never as code, a path, or the name of a secret, file, or server, which closes a hole where `(( calc ))` could read any number in the merged tree. Library callers who pass literals should read the Security section before they upgrade, and anyone whose templates hold a bare `(( /b || c ))` should check its output.

### Security

- A value from a literal, or a value that an operator builds from one, is now always data. It is never code, a path, or the name of something graft reads. In 1.45.1 a string inside a `LiteralValue` could reach code through an operator. `(( calc params.e ))` evaluated the literal text as an expression, and `(( grab (concat params.p "") ))` read whatever path the text named. A literal could also choose the Vault secret that `(( vault ))` and `(( vault-try ))` read, the parameter or secret that `(( awsparam ))` and `(( awssecret ))` read, the store, key, and server that `(( nats ))` used, the local file that `(( file ))` read, the file or URL that `(( load ))` opened or fetched, and the network that `(( static_ips ))` allocated from. Each of these operators now refuses such a value, before it asks any backend, opens any file, or dials any server. The error names the path and the operator and quotes nothing from the value. A `||` fallback, a `(( vault ))` default, or a `(( vault-try ))` list no longer hides the failure. `(( calc ))` still accepts a literal number, or a literal string that reads wholly as one number, as that number. Wrapping a literal in `(( concat ))`, `(( join ))`, `(( split ))`, `(( base64 ))`, `(( base64-decode ))`, `(( stringify ))`, `(( keys ))`, or any other operator keeps it a literal, so no chain of operators turns it back into code or a name. Every refusal matches `graft.ErrLiteralRefused` with `errors.Is`, through the errors that `Merge(...).Execute()` and `Evaluate` return. A document that holds no literal behaves as it did, and the output of `graft merge` does not change.

- Library callers who pass literals will meet three more changes. First, a bracket key that comes from a literal is refused, so a lookup table keyed by a parameter, such as `(( grab meta.sizes[params.size] ))`, now fails, and so does the computed form `(( grab (concat "meta.sizes." params.size) ))`. Second, the check is conservative. A literal anywhere in a code or path argument refuses the whole argument, even when every path the argument can produce is template text, so `(( grab (params.flag ? "meta.a" : "meta.b") ))` fails as well. Third, the result of any operator that read a literal is stored in the tree as a `LiteralValue`, and that includes `(( calc ))`, comparisons, and ternaries as well as the operators that build strings and lists. `Get`, `RawData`, and `ToYAML` remove the wrappers, so what they return does not change, but code that walks the evaluated tree directly sees them, and a second merge of that tree refuses any of those values that an operator reads as code. A custom operator that reads `ev.Tree` directly gets none of this protection, because the checks live in graft's own operators and resolvers.

### Fixed

- A `/` with no left operand before it now begins a reference, the way spruce reads it, so `(( grab /b ))` reads the key `/b`. That covers the start of an expression, the position right after an operator name, and the position after `(`, `,`, `||`, `?`, `:`, or a binary operator. Before, a leading `/` was the division operator. `(( grab /b ))` failed with "no arguments specified to (( grab ... ))", `(( concat /b "x" ))` and `(( grab missing || /b ))` failed to parse, and a bare `(( /b || c ))` or `(( c || /b ))` was left in the output unevaluated. Those bare forms now give a value, so their output changes, and 1.45.1 gave no error to warn of that. A `/` after an operand still divides, with or without a space between them, so `(( a /b ))` and `(( a / b ))` are unchanged. Spruce reads `(( concat "v=" /b ))` as two arguments, but in graft the string is a left operand, so the `/` divides. With a comma, as in `(( concat "v=", /b ))`, graft reads `/b` as a reference.

- A number in exponent form followed directly by a `/`, such as `1e+5/2` or `1.5e3/2`, is now a path, the same way `8/2` is, as it is in spruce. Before, `(( grab 1e+5/2 ))` divided and returned 50000, and `(( grab 1.5e3/2 ))` returned 750, even when the document had the key. `1E5/2` and `1e-5/2` were already paths. A whole expression of that shape, such as `(( 1e+5/2 ))`, now reads as a single reference, so graft leaves it in the output unevaluated, as it does `(( 8/2 ))`. With a space, as in `1e+5 / 2`, the expression still divides.

- A `+` name after a `$` name in a slash segment now stays in the path, so `(( grab a/$X+y ))` reads the key `a/$X+y`, as spruce does. Before, graft read `a/$X` plus `y`.

- A reference that starts with `$.` or `$[` now names a path from the document root, the way spruce reads it, so `(( grab $.meta.a ))` is the same as `(( grab meta.a ))`. Before, graft read the `$` as the start of an environment variable, and every such expression failed with "invalid environment variable syntax". The `$.` form works in every place a reference does, including both sides of `||`, operator arguments, ternary branches, slash paths, and bracket indexes. Inside a loop, `$.svc` names the key `svc` at the document root even when the loop variable is also `svc`, while a plain `svc` or `svc.name` in the same body still reads the loop variable. The same rule holds for a header nested inside a loop over `x`, such as `(( for y in $.x.list ))`, `(( if $.x.flag ))`, or `(( case $.x.kind ))`. Dependency ordering treats a `$.` path the same as the plain path in both evaluator modes. A `$` followed by a name, such as `$HOME`, is still an environment variable. A `$.` with no path after it is now a parse error that says a path must follow the `$`, where spruce overflows its recursion limit.

- Inside a loop body, graft now finds the loop variable with the expression lexer itself, so a name is the loop variable exactly where the lexer reads a reference from the top of the document. Before, the loop rewrite kept its own copy of the lexer's rules, and that copy missed several shapes. It rewrote the name in an environment variable such as `$svc`, in the value of a selector such as `jobs.name=svc.ip` or `jobs[name=svc].ip`, and in the `+name` part of a key such as `a/$X+y`, so each of those failed to resolve. It also read `svc+x` as one key named `svc+x` inside the loop element, where outside a loop the same text adds `svc` and `x`. A loop variable named `true`, `false`, `null`, or `nil` is no longer rewritten, because the lexer reads those names as literals.

- The subject of a `for` loop or a `case` that is any one reference now reads that reference, the same way a `(( grab ))` of it would. That covers `/list`, `$[k]`, `1e+5/2`, and `lists[0]` as well as plain names and `$.` paths. Before, `/list`, `$[k]`, `lists[0]`, and `$.list` failed with "invalid expression", and `1e+5/2` divided, so the loop failed because its iterable was a number.

- `--prune` and `--cherry-pick` now accept a path that starts with `$.`, as spruce does. Before, `--prune '$.meta'` silently removed nothing, and `--cherry-pick '$.meta'` failed with "key not found".

## [1.45.1] - 2026-11-03

This release makes graft read a `/` attached to a reference as part of the path, the way spruce does, so BOSH's `name/index` instance notation works in expressions such as `(( grab jobs.postgresql/0.ips[0] ))`. It also changes how unspaced division behaves, because `a/b` is now a path and division needs a space before the `/`. Before you upgrade, search your templates for a `/` with no space between two operands.

### Fixed

- A `/` attached to a reference is now part of the path, the way spruce reads it, so BOSH's `name/index` instance notation works. Before, `(( grab jobs.postgresql/0.ips[0] ))` failed to parse, and `(( grab jobs.count/2 ))` quietly divided `jobs.count` by 2 even when the document had a key named `count/2`. Division now needs a space before the `/`, as in `(( a / b ))` or `(( a /b ))`. A number followed directly by a `/`, such as `8/2`, is a path too, as it is in spruce. Inside `calc`, nothing changes. A `+name` or a `$name` after the `/` stays in the path, as it does after a `.`. A `/` right after a `.` stays in the path as well, so graft can read back the `(( grab arr.0./x ))` text that `defer` writes. Loops take slash paths too, as a bare subject, as in `(( for ip in jobs.postgresql/0.ips ))`, and in the loop body, where a name after a `/` or a `-` inside a path is never mistaken for the loop variable.

  Two kinds of expression that divided in 1.45.0 behave differently now, so search your templates for a `/` with no space between two operands before you upgrade. A whole expression that divides with no space, such as `(( total/parts ))` or `(( 8/2 ))`, now reads as a single reference, which is the shape BOSH uses for its own variables, so graft leaves it in the output unevaluated and reports no error. An unspaced `/` in the middle of a larger expression, such as `(( a * c/b ))`, now reads `c/b` as a path, so the merge fails with a "could not be found" error unless the document has a key named `c/b`.

- Inside a loop over `svc`, an unspaced `svc-1` now reads the document key `svc-1`, the same way the lexer reads it outside a loop. In 1.45.0 the loop rewrite took the `svc` in `svc-1` for the loop variable, so `(( grab svc-1 ))` failed with a "could not be found" error. To subtract, write `(( svc - 1 ))` with spaces.

## [1.45.0] - 2026-11-03

This release adds `graft.NewLiteral`, which marks a value that graft keeps whole and never evaluates, so a program can merge user input into a document without graft running any operator that input holds. It also makes the `Error()` text of every library error plain and free of document values, and `graft.DetailedError` returns the full text that the CLI prints. Finally, importing the operators package no longer starts background goroutines.

### Changed

- The `Error()` text of every error that `pkg/graft`, `pkg/graft/operators`, and `pkg/yaml` return is now plain. It holds no ANSI color codes, whatever the ansi toggle says, and it quotes no value from a document. That covers wrapped and joined errors, `PartialEvaluationError`, and `MultiError` too. A message still names paths, operators, tags, Go types, and line and column numbers, but it no longer quotes scalar values, key values, secret paths, operator expressions, or the source lines around a parse error, so a library caller can log it or return it from an API. The new `graft.DetailedError(err)` returns the text the graft CLI has always printed, with the values, and with color when the toggle is on, and the CLI now prints that text, so its output is unchanged. Callers who relied on values or color in `Error()` now call `graft.DetailedError`. No error that a caller reaches from the returned one through `errors.Unwrap` or `errors.As` quotes a value either, so `graft.DetailedError` is the only way to the full text. `errors.Is` still finds every sentinel it found before, such as `fs.ErrNotExist`, and `errors.As` still finds graft's own error types. It no longer finds an error from another package, such as a `*fs.PathError` or a YAML parser error, when graft keeps that error's text out of `Error()`.

- Importing `pkg/graft/operators` no longer starts the two background goroutines that clean up idle NATS connections and expired cache entries. Before, every program that imported the package paid for them, even one that never used `(( nats ))`. They now start the first time a NATS operator needs a connection or the cache, and `ShutdownNatsOperator` stops them. It is safe to call whether or not they ever started, and safe to call twice. A NATS operator that runs after a shutdown starts them again.

### Added

- `graft.NewLiteral` wraps a value as a `graft.LiteralValue`, which graft keeps whole. A merge replaces a wrapped value as a single unit and never merges into it, by key, by `name`, or through `(( append ))` and the other merge markers. The evaluator never looks inside it, so a `(( ... ))` string in it stays text, even when it is malformed. `NewLiteral` wraps a deep copy of its argument and turns each `map[interface{}]interface{}` in it into a `map[string]interface{}`. It keeps a typed container, such as a `[]string`, as it is without copying it. It panics when a map or list in the value contains itself, and the panic message quotes nothing from the value. Paths still read through the wrapper, so `(( grab ))`, `||`, `(( keys ))`, `(( concat ))`, `(( join ))`, and `(( inject ))` work on the data inside, and a value that `(( grab ))`, `(( inject ))`, or a bare `(( a || b ))` copies out stays wrapped. When another operator builds a result from wrapped data, any string in that result that holds `((` stays text. Suppose an operator that read wrapped data fails, and its error text holds a key or scalar of 3 or more characters from inside a wrapper. Then `Error()` names only the path. A shorter text is not withheld, and `graft.DetailedError` still returns the original text with the wrapped values in it. Post-processors receive the document with its wrappers in place, so the document `Execute` returns keeps them. Every output writes the plain value with every wrapper removed, and that includes `RawData`, the getters, `ToYAML`, `ToJSON`, `pkg/yaml` `Marshal`, and `encoding/json`. The constructor is `NewLiteral` rather than `Literal` because `graft.Literal` already names an expression type.

## [1.44.1] - 2026-11-03

This release fixes two things in `pkg/yaml` that came up as callers moved to it. `Marshal` now writes a multi-line string that starts with `-`, such as a PEM certificate, as a literal block instead of one double-quoted line, and a `!!float` tag over integer text, such as `!!float 3`, now reads as a float in `graft merge` and `pkg/yaml` alike, where before it failed the document.

### Fixed

- `pkg/yaml` `Marshal` now writes a multi-line string value that starts with `-`, `?`, or `:`, such as a PEM certificate, as a literal `|` block, the way `graft merge` and spruce write it. Before, it double-quoted the string with `\n` escapes. A multi-line key that starts that way keeps its double quotes. A single-line string that starts with one of those characters and a character other than a space, such as `-a`, is still double-quoted, and one with a space or nothing after it, such as `- a` or `-`, is still single-quoted. A multi-line string that a block cannot hold, such as one with trailing spaces on a line or a U+2028 or U+2029 at the start of a line, is double-quoted, and such a string reads back equal through `Unmarshal`.

### Changed

- `graft merge` and `pkg/yaml` now read a scalar tagged `!!float` over integer text as the float of that integer. Before, `a: !!float 3` failed with `cannot decode a !!int scalar as !!float`. Now it reads as `3.0`, and `!!float -7`, `!!float 0x1F`, and `!!float "3"` read as `-7.0`, `31.0`, and `3.0`. spruce refuses this shape, so this is a deliberate difference. `!!int` over float text, such as `!!int 3.0`, is still refused.

## [1.44.0] - 2026-11-02

This release adds `pkg/yaml`, a public package that reads and writes YAML the way the merge engine does, along with an opt-in way to read a document that repeats a mapping key. It also makes one `Engine` safe to share across goroutines. And `graft merge` and `pkg/yaml` now read explicit tags, tabs, block scalars that end the file, and several other shapes the way spruce does, where they used to read them differently.

### Added

- `pkg/yaml` has an opt-in way to read a document that repeats a mapping key. When we set `DecodeOptions.OnDuplicateKey`, `UnmarshalWith` accepts a repeated key at any depth, keeps the last value for structs, maps, `any`, and `Node` targets, and calls our function once for each later occurrence with a `DuplicateKey` that holds the key's path and the positions of both occurrences. Merge keys are never reported. Two merge keys in one mapping merge both sources in order on every target, so a key in the later source wins, and a `Node` target holds them as one `<<` whose value is a sequence of the sources. Every target reads the keys and merge keys of a mapping in turn, as spruce does, so a key written after a merge key that supplies it wins and a merged value wins over a key written before, even when the key or the merge key repeats. `Unmarshal` and graft's merge stay strict.

- `pkg/yaml` is a public YAML package that reads and writes YAML the way the merge engine does. `Unmarshal` and `UnmarshalWith` decode into structs, typed maps, typed slices, and `any`, with YAML 1.1 booleans by default and `DecodeOptions{YAML12: true}` to opt out. `Marshal` and `MarshalWith` write spruce's key order by default and codepoint order with `EncodeOptions{KeyOrder: sortkeys.Lexical}`. `Node` exposes the parsed tree and decodes any part of it, and every decode failure is a `*DecodeError` whose text never quotes the input. A program can drop yaml.v2, yaml.v3, and simpleyaml and use this package in their place. The package documentation lists the differences from yaml.v2 and yaml.v3 and the known limitations.

- `graft.PlainString(d, key)` renders a `Diffable` without color escapes. For graft's own `Diffable` types it reads no package-wide color setting, so concurrent callers can use it safely.

### Changed

- One `Engine` is now safe to share across goroutines that parse, merge, evaluate, and diff at the same time. Each `Merge().Execute()` and `Evaluate` call keeps its working state to itself, so concurrent calls give the results they would give on separate engines. `Configure` and `UpdateOptions` must still not run while another call is in progress, and a `Document` belongs to one call at a time.

- During a run, `graft.GetEngine(ev)` returns a wrapper around the shared engine instead of the engine itself, so an operator must not type-assert it to `*DefaultEngine`. The wrapper answers `GetOperatorState` with the run's own state.

- The operator state an engine holds after a run is the published output of finished runs. The vault references, deferred paths, and vault placeholders it reports accumulate across every run that has finished, and `GetLastEvaluatedPrunedPaths` reports the run that finished last. A caller that needs the outputs of exactly one run uses an engine of its own.

- `graft.Diff` now stores keys and values as written and applies color only when it renders. Values that differ only by color markup now compare as changed.

### Fixed

- `Diffable.String` now prints a key or a value that holds color markup, such as `@R{x}`, exactly as written, whether color is on or off. Before, it read that text as markup, so the braces disappeared and the text took a color of its own. Graft's own colors still apply, and the `graft diff` command was already correct.

- Concurrent merges and evaluations on one shared `Engine` no longer give wrong results. They used to see and clear one another's static IP claims, queued prunes, and queued sorts.

- Concurrent runs with `REDACT` set no longer race on the engine's skip and redact settings.

- The Vault reader no longer races when several runs initialize it at the same time.

- `graft merge` and `pkg/yaml` now read a scalar with an explicit `!!str`, `!!bool`, `!!int`, `!!float`, `!!null`, or `!!binary` tag the way spruce does. Before, `!!str yes` became `true`, `!!str 1.50` lost its trailing zero, `!!int 0b101` and `!!bool ON` failed, and `!!int word` quietly became `0`. Now `!!str` keeps the text as written, `!!bool`, `!!int`, and `!!float` take the YAML 1.1 forms spruce's YAML library takes, and `!!binary` decodes base64. Files read by `(( load ))` and `--go-patch` ops files read their tags the same way.

- A file read by `(( load ))` and the values in a `--go-patch` ops file now read the YAML 1.1 words `yes`, `no`, `on`, and `off`, in any of their cases, the way a merge input reads them, which is also how spruce reads them. Before, a plain `enabled: yes` in a loaded file stayed the string `yes`, while the same line in a merged file became `true`. A quoted word, a `!!str` word, and a block scalar still stay strings. Loaded files and ops files always read these words this way, because the `WithYAMLCompat` engine option applies only to `ParseYAML` and they ignore it.

- A scalar under a tag spruce doesn't resolve now keeps its text, as it does in spruce. Before, `!foo yes` and `! on` became booleans, and `!!timestamp` on text that isn't a date, such as `!!timestamp word`, quietly became the zero time. A `!!timestamp` date now prints as written, and a `time.Time` field in `pkg/yaml` still reads it.

- A literal or folded block scalar that holds only a YAML 1.1 boolean word, such as `a: |-` followed by `yes`, now stays a string, as it does in spruce. Before, `graft merge` read it as a boolean.

- A tag that can't hold its text, such as `!!int word` or `!!bool 1`, now fails the document as it does in spruce. The error names the tags and the tag's line and column, and unlike spruce's message it never quotes the text. A second tag on one node and a tag on an alias now fail too, where before the tag could turn the value into `0`.

- A tab between two characters of a plain scalar now stays in its value, as it does in spruce. Before, `graft merge` and `pkg/yaml` dropped the tab, so `a: x<TAB>y` read as `xy` and `a: 1<TAB>2` read as the integer `12`. A tab at the end of a line or before a comment is still dropped, as spruce drops it.

- A plain scalar continued on a line that starts with `-`, as in `a: v` followed by `  - x`, now reads as it does in spruce. Before, `graft merge` and `pkg/yaml` read everything from that line to the end of the scalar the way they read a folded block scalar, so a comment there became part of the value, a tab or a space at the end of a line stayed, and a deeper line kept the line break before it. `a: v` followed by `  - x #c` read as `v - x #c` where spruce reads `v - x`. The comment now ends the scalar, the blanks at the ends of each line go, and each line break folds to a space. Text after the comment, or a `: ` in such a line, now fails the document as it does in spruce, where before it became part of the value.

- A block scalar whose last line ends the file, with no line break after it, now reads as it does in spruce. Before, a folded scalar there didn't fold when its last line was one character, so `a: >\n  x\n  y` read as `x\ny` instead of `x y`. The spaces and tabs at the end of that last line were dropped too, from literal and folded scalars alike, and `Node.Decode` in `pkg/yaml` kept a line break that the document doesn't have. A last line of blanks that holds a tab, as in `a: |+\n  x\n  <TAB>`, lost its tabs as well, so it read as `x\n` where spruce reads `x\n<TAB>`.

- A tab inside a double-quoted scalar, as in `a: "p<TAB>q"`, no longer breaks the document. Before, the parser lost its place after the tab and skipped the character after the closing quote, so `graft merge` and `pkg/yaml` failed the document or read the rest of the line wrong, in a block mapping and in a flow collection alike. The value now keeps its tab, as it does in spruce, and the nodes after it keep their lines and columns. Single-quoted scalars were never affected.

- A tab after a tag or an anchor, as in `a: !!str<TAB>x` or `a: &n<TAB>x`, now reads as a space does there, as it does in spruce. Before, the tab and the text after it on its line became part of the tag or the anchor's name. A tagged value then went missing, so the next key moved under the tagged one and `a: !!str<TAB>x` followed by `b: 1` merged to `a: {b: 1}`, and a comment after the tab could become the value. An anchor named that way failed the document. Every tag form, anchors, block and flow collections, and keys are covered, and the nodes after the tab keep the lines they have when the tab is a space. Their columns match the space form only on `Node` targets. Everywhere else, including errors from `pkg/yaml` and `graft merge` and the `DuplicateKey` reports on other targets, a column on that line counts the tab as no column, so it is one less per such tab than in the space form. A tag with only a comment after it on its line, as in `a: !!str<TAB># c`, now reads as it does with a space there. Because a tab now reads as the space it stands for, a few documents that 1.43 read by accident now fail as their space forms do. They are mostly of two kinds. One is a tab followed by a space after a `!!map` or `!!seq` tag on a scalar, or after a scalar tag on a collection, as in `a: !!map<TAB><SP>x` and `a: !!str<TAB><SP>{k: v}`. The other is a scalar tag with only a tab after it on its line followed by an indented collection, as in `a: !!str<TAB>` followed by `  c: 1` or `  - 1`. In each case spruce ignores the tag and reads the value. The package documentation lists these shapes under its known limitations.

- A `<<` key with a tab before or after its colon, as in `<<:<TAB>*base` or `{<<:<TAB>*base}`, is now a merge key, as it is in spruce, in block and flow mappings alike. Before, `graft merge` and `pkg/yaml` read it as a plain key named `<<`, so the merged keys went missing and `<<` showed up in the output.

- A mapping that holds a null key, such as `~` or `null`, beside a string key whose text is `null`, such as `"null"` or `!!str null`, now fails with "mapping key already defined", and `UnmarshalWith` with an `OnDuplicateKey` callback reports the later key and keeps its value. spruce prints both keys, which a map with string keys can't hold, and graft used to keep only one of them with no error. A null key beside a string key whose text is `~`, such as `"~"` or `!!str ~`, now reads as two keys, as it does in spruce, where before it failed as a repeated key. Two null keys spelled differently, such as `null` and `~`, still read as one key that holds the later value, as they do in spruce. The error `graft merge` prints for a repeated key no longer quotes the key.

- A scalar tag such as `!!str` followed by an anchor now reads as the anchor followed by the tag does. Before, when the anchor's value didn't start on the anchor's line, the parser skipped the token after the value, so a key went missing with no error. `a: !!str &n {k: v}` followed by `b: 1` merged to `a: {k: v}` without `b`, and `a: !!str &n` with its scalar on the next line lost the key after it in the same way. A scalar on the next line now reads as it does in spruce. A collection under the scalar tag now fails the document, as it already did with no anchor or with the anchor first.

- A tag with nothing after it on the last line of a file, such as `a: !foo` followed by a line break, now reads as the empty string, as it does in spruce. Before, `graft merge` and `pkg/yaml` read null under a custom tag, a verbatim tag, the bare `!`, and a `!!set`, `!!map`, or `!!seq` tag there, and so did `Node.Decode` on a tagged scalar with no text that a caller built.

- A tag with no value before the next key or list item no longer moves that key or item under it. Before, `a: !foo` followed by `b: 1` merged to `a: {b: 1}`, and `- !foo` followed by `- 2` and `- 3` merged to `[[2, 3]]`, so keys and items sat a level too deep and an anchor on the tagged node changed what its aliases named. That held for a custom tag, a verbatim tag, the bare `!`, and `!!set`, with an anchor before or after the tag, and with a space, a tab, a comment, or blank lines after them. `graft merge`, `graft json`, `graft diff`, and `pkg/yaml` now read the empty string there, as spruce does. A core tag in the same place, such as `a: !!str` or `- !!str &n` before the next key or item, used to fail the document and now reads as it does in spruce too, which is the empty string under most tags, null under `!!null`, and an error that gives the tag's line and column under `!!int`, `!!float`, and `!!bool`. A node on the next line that is indented under the tagged key or item is still its value. A key on the next line reads as it does anywhere else, so a null key such as `~` or `Null` there is the null key, as in spruce, and not a string key that keeps its spelling.

- A custom, verbatim, or bare `!` tag with no value before a comma or the end of a flow collection, as in `a: {k: !foo &n, w: z}` or `a: [!foo , z]`, now reads as the empty string, as it does in spruce. Before, it failed the document. A tag with the comma or the bracket right after it, as in `a: [!, z]`, still fails, because spruce reads that character as part of the tag's name.

## [1.43.1] - 2026-10-27

This release fixes `graft install-aliases` on Linux, where it put the `jq`, `yq`, and `spruce` links in a directory that isn't on `PATH`.

### Fixed

- On Linux, `graft install-aliases` now puts its links beside the `graft` we ran, as the shell found it on `PATH`, and points them at that path. Before, Linux reported only the resolved binary, so a Homebrew install put the links in the versioned `Caskroom/graft/<version>` directory, where the shell never looked for them and an upgrade would remove them. If we ran 1.43.0's `graft install-aliases` on Linux, running it again after upgrading installs the links where they belong.

## [1.43.0] - 2026-10-27

This release adds `graft jq`, a jq-compatible command that runs jq programs over JSON and YAML with an engine built inside graft, `graft yq`, its counterpart for yq expressions, and `graft install-aliases`, which lets graft answer to the names `jq`, `yq`, and `spruce`. It brings all three jq phases and the first two yq phases. Measured against our coverage inventory of jq 1.8.2 behavior, `graft jq` passes 98 percent overall at the end of phase J3, and it passes 100 percent of the regular expression entries. Measured against our coverage inventory of yq 4.54.1 behavior, `graft yq` passes 98 percent overall at the end of phase Y2. The per-area figures are in [the jq guide](docs/user-guide/jq.md) and [the yq guide](docs/user-guide/yq.md).

### Added

- The compatibility report for phase Y2 puts `graft yq` at 98 percent overall, with operators and flags at 98 percent, formats at 94 percent, meta at 99 percent, and exit codes and the command line at 100 percent. The seven entries that differ are deliberate departures that cover exact decimal arithmetic, the special number spellings, the PCRE regular expression dialect, the missing `system` operator, and anchors that stay names rather than pointers. The 25 entries for formats other than YAML and JSON are recorded as out of scope, so they count toward neither the percentage nor the departure cap.

- The compatibility report for phase J3 puts `graft jq` at 98 percent overall, and every area except numbers, dates, and math passes in full. The floor sits at 98 percent because the exact decimal departures hold the inventory to 98.1 percent at most. Regular expressions now take subroutine calls such as `\g<name>`, the absent operator `(?~...)`, and grapheme clusters with `\X`, and long matches such as `.*[xy]` finish in time that grows in line with the input. Input literals that jq refuses are refused too, and a chain of `setpath` calls no longer copies the object each time. Two entries that read YAML where jq reads strict JSON are recorded as deliberate departures that count toward neither the percentage nor the departure cap.

- `graft jq` runs a jq program over JSON or YAML from files or standard input, with jq's flags for input, output, variables, and exit status. It also reads multi-document YAML streams, prints YAML with `-o yaml`, sorts keys with `-S` and `--sort-keys=lexical|spruce|none`, and runs `graft merge` or per-document operator evaluation first with `-m` and `-E`. Errors use graft's diagnostics, and exit codes match jq's.

- The compatibility report for phase J2, which completes the language, puts `graft jq` at 97 percent overall. The figures by area are in the table below. Modules and streaming now pass in full, so `-L`, `import`, `include`, `--stream`, and `--seq` work as they do in jq. The numbers, dates, and math rows stay below 100 percent because `graft jq` keeps exact decimal arithmetic, its own resource limits, and Go's math library, and each case where that gives a different answer from jq is recorded as a deliberate departure. Most of the math departures are one unit in the last place, because jq on macOS calls Apple's libm where graft uses Go's math on every platform, and `gamma` still returns the log of the gamma function as glibc's does, where jq on macOS returns the gamma function itself.

  | Area | Passing | Phase |
  |------|---------|-------|
  | Grammar | 100% | J2 |
  | Builtins | 100% | J2 |
  | Strings | 100% | J2 |
  | Regular expressions | 96% | J2 |
  | Exit codes | 97% | J2 |
  | Flags | 100% | J2 |
  | CLI | 97% | J2 |
  | Numbers | 80% | J2 |
  | Dates | 96% | J2 |
  | Math | 73% | J2 |
  | Modules | 100% | J2 |
  | Streaming | 100% | J2 |

- `graft jq` adds jq's `IN`, `INDEX`, and `JOIN` builtins in every arity jq 1.8.2 defines.

- Regular expressions in `graft jq` take `\R` for a line break, `\K` to reset the start of the match, and conditional groups such as `(?(1)yes|no)`, which test whether a group has captured. The PCRE flavor in `pkg/regex` takes them too, as PCRE2 does. A conditional whose only branch is not empty, such as `(?(1)b)`, matches the empty string when its group hasn't captured, as in PCRE2. jq's search misses matches through one when something follows it, so `(a)(?(1)b)c` matches `abc` in graft and finds nothing in jq.

- `graft install-aliases` links `jq`, `yq`, and `spruce` to graft, or installs copies on Windows, and `--remove` takes them away again. A link named exactly `jq` runs `graft jq`.

- `graft jq --repl` opens the debugger on the inputs, and `graft debug` gains the `jq`, `select`, and `watch` query verbs and `break jq:` paths. The `yq` verb runs yq expressions in the same session.

- The Go packages `pkg/jq`, `pkg/query`, `pkg/query/value`, `pkg/regex`, `pkg/decimal`, and `pkg/sortkeys` are new and stable, so we will keep their exported names compatible from this release on, as the module's v1 promise says. The `pkg/yq` package is stable on the same terms.

- `graft yq` runs a yq 4.54.1 expression over YAML or JSON and keeps the comments, styles, anchors, and tags of the input. It supports `eval` and `eval-all`, `-i`, `-n`, `-e`, `-o`, `-p`, `-I`, `-N`, `-P`, `-r`, `-0`, `-S` and `--sort-keys` with named modes, `-m` and `-E` for merging first, `--repl`, `-f` for front matter, and `-s` and `--split-exp-file` for writing each output to a file named by an expression. YAML and JSON are the only formats, and every failure exits 1 as yq does.

- A link named exactly `yq` runs `graft yq`.

- The flags `-c` and `--yaml-compact-seq-indent` make `graft yq` print sequences without indenting them under their parent key, as yq does.

### Changed

- Because `graft jq` and `graft yq` are new in this release, nothing in the section below changes behavior you had in v1.42.5. It is here so you can see what the new commands do differently from jq and yq.

- `graft jq` does exact decimal arithmetic, so `0.1 + 0.2` is `0.3` where jq prints `0.30000000000000004`. Passing `--float-numbers` restores jq's arithmetic. `graft yq` does the same and has the same flag, where yq computes in int64 and doubles.

- `graft jq` does not define `date`, `dateadd`, and `datesub`, because jq 1.8.2 dropped them, so a program that calls one fails to compile as it does in jq. `todate` and `todateiso8601` give the same output.

- `graft jq` fails a program that is blank, holds only comments, or holds only definitions and module directives with jq's "Top-level program not given" error and exit code 3.

- `localtime`, `strflocaltime`, and the local-time round trip through `mktime` read `TZ` at each call. `TZ` is read as a zone name such as `Europe/Paris`, and a POSIX string such as `UTC+3` isn't parsed, so graft works in UTC for it where jq applies the offset.

- `fromjson` reads `nan` as NaN rather than null, and a format such as `@nosuch` on a string with nothing to interpolate does not fail, because jq applies a format only to the values an interpolation produces.

- Inside a lookbehind, the Oniguruma flavor that `graft jq` uses needs one length, as jq does, and refuses anything else with jq's "invalid pattern in look-behind" error. A repeat of one literal, class, or backreference that starts a branch counts at its fewest repetitions first, so `(?<=a+|b)` is accepted while `(?<=xa+)`, `(?<=a|bc)`, and `(?<=bb+|bc)` are refused.

- The regular expression builtins of `graft yq` use PCRE syntax. `from_unix` fails on seconds outside the range of int64 where yq saturates, and the `system` operator and XML input and output are not supported.

### Documentation

- New user guide pages describe [graft jq](docs/user-guide/jq.md), [graft yq](docs/user-guide/yq.md), and [aliases](docs/user-guide/aliases.md), and the release notes explain how to use graft as `jq` and `yq`.

## [1.42.5] - 2026-10-21

This release moves the build to Go 1.27.3 with updated dependencies and changes no behavior.

### Changed

- Release binaries and the container image are now built with Go 1.27.3, the current patch release, instead of 1.27.2.
- The module's `go` directive moves from 1.27.2 to 1.27.3, so `go install` and library consumers now need Go 1.27.3 or newer.

## [1.42.4] - 2026-10-16

This release teaches `static_ips` to treat a subnet with no static range as an empty pool, so an AZ that only gives out dynamic IPs no longer fails the merge.

### Fixed

- `(( static_ips ))` now treats a subnet with no `static` key as an empty pool, so an AZ that only gives out dynamic IPs no longer fails the merge when no instance needs a static IP from it. An instance that does need one from such an AZ still fails with the usual pool-size error. spruce rejects such files, but graft now merges them.

## [1.42.3] - 2026-10-16

This release lets `static_ips`, `prune`, and `sort` handle names and keys that contain dots, which is what Genesis 3 named cloud configs produce. It also moves the build to Go 1.27.2 with updated dependencies.

### Changed

- Release binaries and the container image are now built with Go 1.27.2, the current patch release, instead of 1.27.1.
- The module's `go` directive moves from 1.27.1 to 1.27.2, so `go install` and library consumers now need Go 1.27.2 or newer.

### Fixed

- `(( static_ips ))` now finds a network whose name contains dots, such as the `ocfp-lab-ocf.rabbitmq.net-rabbitmq` networks that Genesis 3 cloud configs define. The operator used to split the name on its dots and fail with `` `$.networks.ocfp-lab-ocf` could not be found in the datastructure ``. Instance group and job names with dots already worked, and still do.
- `(( prune ))` now removes a key inside a list entry whose name contains dots, and a map key that contains dots, such as `meta.a.b: (( prune ))`. graft used to leave the literal `(( prune ))` in the output. The same fix covers the `(( grab X || (( prune )) ))` fallback, a `(( prune ))` marker in a later file that lands on existing content, and a marker that an `(( inject ))` value lands on. spruce has the same defect, so graft's output now differs from spruce's for these files.
- A `(( sort ))` marker in a later file now sorts a list inside a list entry or under a map key whose name contains dots. The merge used to fail with `` `$.groups.a` could not be found in the datastructure ``.

## [1.42.2] - 2026-10-03

`graft merge` now writes every string and key in the style spruce writes it, so its output matches `spruce merge` byte for byte across our differential tests. Merged files can therefore differ in their bytes from what 1.42.1 wrote, although the values they hold are the same apart from the fixes listed below. graft also reads CRLF files, next-line characters, aliases, end markers, directives, anchors, and tags the way spruce does, and `graft diff` places more comments where spruce places them.

### Fixed

- `graft merge` and `graft json` no longer misread a quoted scalar that breaks across lines in a file with CRLF line endings. `k: "q` followed by `  r s"` used to merge to `q\nr s`, where spruce and the same file with LF line endings give `q r s`, and a blank line inside the scalar gained two extra newlines. The same fix covers files pulled in by `(( load ))` and `--go-patch` files. A parse error in a CRLF file no longer shows `\r` in its snippet.
- `graft merge` and `graft json` no longer turn an alias into null when its anchor was defined inside another anchored collection. `x: &o` holding `p: &p v` and `q: *p`, followed by `r: *o`, used to merge with `q: null` in both places, where spruce gives `q: v`. An alias to a name that is defined again inside its own first definition now reads the inner one, so `a: &x [&x 1, *x]` merges to `[1, 1]`, as it does in spruce. A document whose aliases expand to more than 400,000 nodes now fails with the recursion error instead of exhausting memory.
- `graft merge`, `graft json`, and `graft diff` now read a key that starts with `...#`, such as `...#c: 2`, as the key `...#c`, the way spruce does. The merge used to fail on it, and the diff dropped it without a word.
- A flow collection entry that starts a line with `...` and text, such as `...x` in `a: [1,` followed by `...x]`, now merges and diffs as the string `...x`, as it does in spruce. graft used to fail the file. An entry that runs on to the next line still fails, where spruce joins the two lines.
- `graft merge`, `graft json`, and `graft diff` now fail with exit code 2 on an anchor or alias name that holds a character other than a letter, a digit, `_`, or `-`, such as `&a[1]` or `*a!`, with spruce's message `did not find expected alphabetic or numeric character`. graft used to accept the longer name, so `&a[1]` followed by `...x: 2` merged as if the anchor were not there.
- `graft merge`, `graft json`, and `graft diff` now fail with exit code 2 on a tag that spruce cannot scan, with spruce's message for it. That covers three cases. The first is a tag that holds a character no tag may hold, such as `!a^b`. The second is a verbatim tag with no closing `>`, such as `!<x`. The third is a `%` that starts no escaped UTF-8 sequence. graft used to read each one as a custom tag, so `!a^b` followed by `...x: 2` merged as if the tag were not there. `graft diff` also fails on a tag with nothing after its handle, such as `a: !! 1`, as spruce diff does, while `graft merge` still reads it, as spruce merge does.
- `graft merge` and `graft json` now fail with exit code 2 on a file whose first line that is not blank or a comment is a `...` line, as spruce does. They used to merge the content after it, or `{}`. `graft diff` still accepts such a file.
- `graft merge` and `graft json` now check `%YAML` and `%TAG` directives the way spruce does. A file that opens with `%YAML 1.2`, declares a handle twice, or has no `---` after its directives now fails with exit code 2 and spruce's message, where graft used to merge it. Two directives before a `---` now merge, and so does a directive that follows the first document's content, such as `x: 1` followed by `%YAML 1.1` and `---`, which ends the first document there. graft used to fail both with `unexpected directive value`.
- When a merge finds a cycle in a file that opens with a directive, the cycle report now gives each operator's line, such as `a.yml:3`, as it does for any other file.
- `graft merge`, `graft json`, and `graft diff` now read a next-line character (U+0085) as a line break, as spruce does. A double-quoted scalar that holds one, such as `a: "q` and `  r"` split by U+0085, used to keep the character and both spaces, where spruce folds the break and gives `q r`. Two entries joined by the character, such as `a: 1` and `b: 2`, used to fail the file, and now merge. A plain scalar that holds it, such as `a: x` and `y` split by U+0085, now fails with exit code 2, where graft used to accept it, and `graft diff` of such a file no longer reports a type change. A line-separator character (U+2028) in a double-quoted or plain scalar is still read as text, which differs from spruce.
- A value read from a NATS key-value or object store now goes through the same depth check as a merge input before graft decodes it. A value that nests thousands of unclosed brackets used to make the decoder spend close to a gigabyte before it failed, and now the check stops it at once. A YAML or JSON object reports the max-depth error, while a key-value entry or a plain-text `.yaml` object falls back to its raw string, as it does for any value that fails to parse. A value that holds several YAML documents yields the first one, as it did before.
- The persistent parse cache and the merge output cache now key on the build as well as the version. Two dev builds cut from one release share a version string, so one used to replay the other's cached results, including a result for an input the newer build rejects. The key now also holds the build's revision, its modified flag, and the size and modification time of the running executable. Release builds lose nothing, since their version already differs, but a reinstall of the same binary file with a new modification time starts a cold cache.
- `graft diff --changes` now lists the file-level entry, such as a change in the order of Kubernetes resources, after the added and removed entries instead of ahead of them. The default report already ends with `(file level)`, and now the change list reads the same way, with the cause before the effect. The counts in the header are the same as before.
- `graft json --strict` now refuses a mapping key that YAML reads as something other than a string, as it does in spruce. A key such as `1`, `1.5`, `true`, `yes`, `~`, or one tagged `!!int` makes the command exit 2 with `file.yml[0]: non-string keys found during strict JSON conversion` and print no JSON. The flag used to be accepted and do nothing. A quoted key such as `"1"` still passes, and so does a bare `y` or `n` key, which spruce refuses because it reads those as booleans.
- `graft diff` now prints a comment that follows a flow entry whose value is a collection. In `r: {` holding `k0: []` and then `# c1` on its own line, the comment used to be dropped, where spruce prints it under the entry. The same holds when the value is a map, such as `k0: {a: 1}`, and when the flow collection is a sequence of pairs.
- `graft diff` now prints a comment that follows a tag or an anchor, and prints it in spruce's order. In `--- &a # c1` followed by `x # c2`, the report used to show `# c2` ahead of `# c1`, where spruce shows `# c1` first. The comment used to be dropped altogether when the file has no `---` line, as in `!!str # c1` followed by `x`, and when an anchor sits ahead of a block sequence, as in `k: &a # c1` followed by `- x`. A comment on the `---` line of a sequence whose first item is nested or on the next line, such as `--- &a # c` followed by `-` and then `x`, is now printed as well.
- `graft diff` now fails with exit code 2 on a directive that follows a `...` and has no `---` after it, as spruce does. A file that holds `a: 2`, then `...`, then `%YAML 1.1` used to diff as though the directive were not there, and it now fails with spruce's message, `did not find expected <document start>`. The same goes for a directive that another `...` follows. A directive that spruce rejects in that place, such as `%YAML 1.2`, fails with spruce's message for it.
- `graft diff` now reads a core tag that sits over a node of another kind, as spruce does. A file such as `--- !!map` followed by `- a`, or `k: !!str` followed by an indented `- a`, used to fail with exit code 2 and a message such as `could not find map`. graft now reads the node as the list or map it is, keeps the tag, and reports the difference with exit code 1, so `!!map` over a list counts as a list, and a plain value tagged `!!map` reports its type as map. Every other parse error fails exactly as it did before.
- `graft diff` now places a comment that follows a bare `-` the way spruce does. A dash with no value holds no comment, so in `-` followed by `# c9`, the report used to print `# c9` under the dash, where spruce leaves it out. When the dash's item starts further down, the comment now reaches that item. In `m:` holding a bare `-`, then an indented `# c4`, a blank line, and `k0: 1`, the report used to drop the comment, and now it prints `# c4` under `k0: 1`, as spruce does. The same goes for a comment under nested bare dashes whose item is a scalar such as `- null`.
- `graft merge` now writes each string value and key in the style spruce writes it, and so does the YAML that `graft diff --unified`, `--side-by-side`, and `--changes`, the merge history, and the debug output print. A string that can't be written plain, such as `?`, `---`, or `*.uaa.((system_domain))`, comes out single-quoted, and a type lookalike such as `1.0`, `yes`, or `+.inf` comes out double-quoted. A string that holds a tab is double-quoted with the tab escaped, where graft used to write a lone tab raw, so the merged file read it back as null. A multi-line value, including the output of `(( stringify ))`, is usually a literal block. It is double-quoted instead when it ends in a space, when one of its lines ends in a space, or when it holds a tab, a carriage return, or another character that a block scalar can't carry. A long string folds at a space past column 80, as it does in spruce. A string graft used to quote for no reason, such as the IP range `10.0.0.2 - 10.0.0.20`, is now plain. The default `graft diff` report is unchanged.
- `graft merge` now writes a key that spans lines, or one that would run past 128 bytes, in the explicit `? key` form, with its value after a `:` on the next line, as spruce does. graft used to write a multi-line key as a bare block scalar followed by `:`, which reads back as one string rather than a mapping, so a second merge of the output failed.
- `graft merge` and `graft json` now keep a quoted key that is a YAML 1.1 boolean word, such as `"yes"`, `'No'`, `"on"`, or `"OFF"`, exactly as written, as spruce does. graft used to write a private-use character (U+E0DA) in front of each such key.
- `graft merge`, `graft json`, and `graft diff` now read a block scalar with an indentation indicator, such as `|2-` or `|2+`, when its empty lines hold fewer spaces than its indentation, as spruce does. spruce writes such a block for a value that starts with a space or a line break, so graft merge writes one too, and graft used to fail on it in two places. The first is the last value in a file, as in `k: |2-` followed by an empty line, `  a`, and the blank line after the document. The second is a block of empty lines followed by another key or item, such as `a: |2+`, an empty line, and `b: 1`. A `|2+` block at the end of a file still gains the blank line the merge prints after the document each time it is merged again, as it does in spruce.
- `graft merge`, `graft json`, and `graft diff` now read a line separator (U+2028) or paragraph separator (U+2029) in a single-quoted scalar or a literal block scalar as a line break, the way spruce does. spruce writes a value that holds one, such as `"a\Lb"`, as `'a`, the separator, and `  b'`, with the indentation of a new line after the separator, and reads those spaces as indentation. graft used to keep them in the value, so each merge of its own output added two more spaces. The spaces and tabs around the separator in a single-quoted scalar are now dropped, and in a literal block the indentation after it is dropped and the separator at the end of the content is chomped like any line break. The value now reads back as `a`, the separator, and `b`, and a second merge gives the same bytes as the first. A line of a literal block that starts with the separator, which spruce writes for a value such as the separator, a line feed, and `x`, still fails to read in graft, as `docs/spruce/known-gaps.md` describes.
- `graft merge` now prints spruce's message when a file's root is a scalar or a list rather than a map, which is `Root of YAML document is not a hash/map: type assertion to map[interface]interface{} failed`. graft used to print `root of YAML document is not a hash/map`, and the debug output and the error that the library's `ParseYAML` returns used the same old text. A script or a library caller that matches the old lowercase message needs to match the new one. The exit code is still 2.

## [1.42.1] - 2026-10-03

`graft diff` now runs on graft's own goccy-based parser and renderer instead of homeport/dyff, and its output still matches `spruce diff` byte for byte. `graft merge` and `graft json` now read only the first document of each input, and they fail instead of silently dropping content they can't place.

### Changed

- Release binaries and the container image are now built with Go
  1.27.1, the current patch release, instead of 1.27.0.
- The module's `go` directive moves from 1.26.6 to 1.27.1, so
  `go install` and library consumers now need Go 1.27.1 or newer.
- `(( split "/<pattern>" ... ))` regex splits now run on
  `dlclark/regexp2` v2 instead of v1. Split results and the
  invalid-pattern error messages are unchanged across the bundled
  `examples/split` documents and a set of lookaround, backreference,
  atomic-group, zero-width, and multibyte cases.
- The default `graft diff` report now honors `--color`, `--no-color`, and `NO_COLOR`. With none of them set, it colors in exactly the cases spruce does: when stdout is a terminal and `TERM` isn't `dumb`, never on a plain Windows console, and with 24-bit color only when `COLORTERM` is `truecolor` or `24bit` (the 16-color palette otherwise).
- `graft merge`, `graft diff`, `graft json`, and files pulled in by `(( load ))` now read an unquoted `{{...}}` template placeholder in a value position, such as `curlies: {{my-variable_123}}` in a Concourse pipeline, as the plain string `{{my-variable_123}}`. `graft merge` writes it back single-quoted, and `graft diff` reports a change from `{{x}}` to `{{y}}` as a value change. This is a deliberate divergence from spruce, which reads such a placeholder as an empty nested map, reports no difference between `a: {{x}}` and `a: {{y}}`, and panics when a placeholder sits in a simple list. A placeholder used as a mapping key and an unbalanced run such as `{{{{` are still parse errors.
- A `graft merge` parse error on a line that holds a `{{...}}` placeholder now shows the quoted form of the placeholder in its snippet, such as `'{{x}}'` for `{{x}}`, so the columns after the placeholder shift by two.
- `graft diff` now parses its inputs with goccy/go-yaml, as `graft merge` already does. A parse error keeps spruce's `unable to parse data from <file>: yaml: ` prefix and exit code 2, but the message after it is goccy's, and the line number can differ from spruce's for unterminated quotes, unclosed flow collections, bad indentation, and errors where spruce prints no line. A few inputs spruce rejects now diff cleanly, such as the `\/` escape, raw control characters, and `%YAML 1.2`, while complex mapping keys and empty tagged nodes such as `a: !!str` are now parse errors. A file with CRLF line endings now diffs exactly as its LF copy does, without the extra blank line spruce prints above a commented key. `docs/user-guide/diffing.md` lists every known difference.
- `graft diff` now renders its default report with graft's own code instead of homeport/dyff, and the output still matches `spruce diff` byte for byte, in plain text and in color, apart from the differences listed above. graft's build no longer imports homeport/dyff, gonvenience/ytbx, the other gonvenience modules, go.yaml.in/yaml/v3, or their color and string helpers. graft's own code now parses and encodes YAML through goccy/go-yaml. The `{{...}}` placeholder and bare `-` rewrites run in `graft merge`, `graft diff`, `graft json`, and `(( load ))`, but the debugger's file reader in `cmd/graft` still applies only the inject-key quoting. gopkg.in/yaml.v2 stays in the build graph through go-patch, and go.yaml.in/yaml/v3 stays in `go.mod` only as an indirect requirement of go-patch's tests. The ported code carries its upstream license notices in `THIRD_PARTY_NOTICES`.
- `graft merge` now reads only the first document of each input, as spruce does, so a syntax error or deep nesting in a later document no longer fails the merge or costs hundreds of megabytes of memory. A `%YAML` or `%TAG` directive stays with the first document, and graft strips a leading UTF-8 byte order mark, including from go-patch files, so the mark no longer ends up in the first key or breaks the parse.

### Fixed

- `graft merge` no longer turns a file that opens with a `%YAML` or `%TAG` directive into `{}` with exit code 0. It now merges the content that follows the directive, and it also checks that content for an alias that contains itself.
- `graft merge` and `graft json` now fail with exit code 2 instead of silently dropping content that follows a `...` document-end line without a `---` before it, as spruce does. They also fail on a line that starts with `...` followed by text, such as `...#c` or `...x`, which goccy reads as a document end but spruce reads as text. Merging `a: 1`, `...#c`, and `q: 1` used to print only `a: 1` and exit 0.
- `graft merge` and `graft diff` now keep a key that starts with three dots, such as `...x: 2`. The merge used to drop the key, rename it, or fail, and the diff used to drop or reject it.
- `graft diff` now fails a document that follows a `...` line without a new `---` line, with exit code 2 as spruce does, instead of reporting it as a second document. `graft merge` reads only the first document, so a later document does not reach this check.
- `graft diff --changes`, `--unified`, and `--side-by-side` now diff every document instead of only the first, so a change in a later document is now reported and exits with code 1, where before it went unreported and exited with code 0. They pair documents the way the default report does, and when an input has more than one document, each change or hunk is labeled `(document #N)`.
- `graft diff --changes`, `--unified`, and `--side-by-side` now report a change in the order of Kubernetes documents under a `(file level)` heading with the old and new name lists, as the default report does, instead of reporting nothing and exiting 0.
- `graft merge` and `graft json` now fail on an alias that sits inside its own anchor's collection, with spruce's message `anchor 'a' value contains itself`, instead of reading it as null and exiting 0. The `(( load ))` operator runs the same check on the file it reads.
- `graft merge` and `graft json` now report input nested more than 10,000 levels deep with the single recursion message that merge already gives from 4,096 levels, instead of a message that gives the file name and a parse error. graft also checks the nesting depth before it tokenizes the input, so a megabyte of unclosed `[` is rejected quickly instead of allocating about 300 MB first.
- `(( load ))` now reads a bare `-` list terminator as a null entry, as `graft merge` does, instead of letting it swallow the key that follows it.
- `graft json` now applies the same input rewrites as `graft merge`, so a bare `-` list terminator reads as a null entry instead of swallowing the key that follows it, and a `<<<:` inject key reads as the key `<<<` instead of failing to parse. Both now match `spruce json`.
- When `graft diff` can't render one difference, such as a `!!binary` value that isn't valid base64, it now prints the report up to that point and exits 1 with nothing on stderr, as spruce does, instead of exiting 2 with an error.
- `graft json` now cuts each part of a file to its first document and checks the depth of that document, as spruce does. Before, a header with a trailing space, a comment, or CRLF line breaks left the next document in the same part, so a syntax error in it failed the conversion and deep nesting in it reached the parser unchecked.
- Added and removed list entries in `graft diff --changes`, `--unified`, and `--side-by-side` are now numbered by their real index, so appending `b` and `c` to `[a]` reports `l[1]` and `l[2]` instead of `l[0]` and `l[1]`, and an entry at `l[2]` now sorts before one at `l[10]`. This also corrects the paths that `graft merge --history` reports for appended list entries.
- When `graft diff` can't render a difference, the error now names the path that failed, using `(root level)` or `(file level)` where the path has no elements, and it says which document failed when the input has more than one.
- A root-level entry in `graft diff --changes` no longer prints trailing spaces after the kind of change, and a whole document that only one input has no longer prints doubled or trailing spaces.
- `graft diff` now places comments as spruce does in several layouts: after a tag or an anchor on a `---` line, after a tagged scalar root, on a `...` line, inside a flow collection that starts on the `---` line, and on keys and values inside nested flow maps and sequences. It also keeps a blank line after a comment in a flow collection only where spruce does.

## [1.42.0] - 2026-09-09

A graft installed under the spruce name now writes `merge` output that
matches spruce's byte for byte, which repairs Genesis's `.genesis/config`
round trip. Under the graft name nothing changes.

### Fixed

- `graft merge` invoked under the spruce name (a `spruce` symlink, copy,
  or hardlink on `PATH`, the Genesis drop-in deployment) now omits the
  leading `---\n` document-start line by default, so its output matches
  `spruce merge` byte for byte. Genesis prepends its own `---` header to
  the output of `spruce merge --skip-eval -` when it writes
  `.genesis/config`, and graft's marker turned that file into two YAML
  documents that `spruce json` refused to load. Genesis cannot pass
  `--no-doc-start` because real spruce would reject the flag, so the
  binary name carries the default instead. Under the graft name the
  marker stays, as before. `GRAFT_NO_DOC_START` now also honors
  `false`/`0`/`no`/`off`, so an operator can force the marker back on
  under the spruce name; an explicitly given `--no-doc-start` flag still
  wins over both the environment and the name. See
  [graft merge](docs/reference/cli.md#graft-merge).

## [1.41.0] - 2026-09-03

The AWS operators and `WithAWS`/`WithAWSTarget` backends move from the
archived `aws-sdk-go` v1 to `aws-sdk-go-v2`. Environment variables,
credential resolution, and operator behavior stay the same.
MFA-protected role assumption is now complete, and the long-ignored
HTTP timeout is finally honored.

### Added

- MFA-protected AWS role assumption. Set `AWS_{TARGET}_MFA_SERIAL` (or,
  for the un-namespaced default target, `AWS_MFA_SERIAL`) to require an
  MFA code for `sts:AssumeRole`. The code itself comes from
  `AWS_{TARGET}_MFA_TOKEN`/`AWS_MFA_TOKEN` when set, or graft prompts for
  it on stderr when stdin is a terminal, or fails with an error naming
  the variable to set. A profile's own `mfa_serial` in `~/.aws/config`
  now works too, whether or not a target also sets its own MFA serial.
- `pkg/graft.AWSConfig` gains `MFASerial` and `MFATokenProvider` fields
  so library callers using `WithAWS`/`WithAWSTarget` can supply MFA
  credentials programmatically, with the same env-token/prompt/error
  fallback when `MFATokenProvider` is left `nil`.

### Changed

- AWS operators and `WithAWS`/`WithAWSTarget` now run on
  `aws-sdk-go-v2` instead of the archived `aws-sdk-go` v1. Credential
  resolution, environment variables, and operator behavior are
  unchanged, with the exceptions called out below.
- `AWS_{TARGET}_HTTP_TIMEOUT` is now honored (default `30s`); it was
  previously parsed but never applied, so a request that used to hang
  indefinitely against an unreachable endpoint now fails after the
  configured timeout.
- `AWS_{TARGET}_MAX_RETRIES` keeps its documented "number of retries"
  meaning: a value of `n` now maps to the SDK's `RetryMaxAttempts` of
  `n + 1` (v2 counts total attempts, not retries), so the effective
  retry count is unchanged from v1.
- `AWS_{TARGET}_DISABLE_SSL` now only rewrites an `https://`
  `AWS_{TARGET}_ENDPOINT` to `http://`; it has no effect when no
  endpoint is set, since AWS itself does not serve plaintext.
- The un-prefixed AWS path now honors the SDK's own `AWS_ENDPOINT_URL`
  (and per-service `AWS_ENDPOINT_URL_SSM`/
  `AWS_ENDPOINT_URL_SECRETS_MANAGER`), `AWS_MAX_ATTEMPTS`, and
  `AWS_RETRY_MODE`, which v1 ignored. A named target's
  `AWS_{TARGET}_ENDPOINT` and `AWS_{TARGET}_MAX_RETRIES` still take
  precedence for that target.

### Removed

- `AWS_{TARGET}_S3_FORCE_PATH_STYLE`. graft has no S3 client, so this
  variable never had an effect under v1 either.
- `AWS_{TARGET}_CACHE_TTL` and `AWS_{TARGET}_AUDIT_LOGGING`. Both were
  parsed onto the target and consumed by nothing; the AWS result cache
  has no TTL, and audit logging is the engine-level `WithAuditLogger`.

## [1.40.2] - 2026-09-03

A dependency housekeeping release. `(( calc ))` moves off the archived
`Knetic/govaluate` onto its maintained `casbin/govaluate` fork with the
grammar and results unchanged, and `graft diff` stops over-reporting
changes on large YAML documents that repeat a common line.

### Changed

- `(( calc ))` expressions now run on the maintained `casbin/govaluate`
  fork instead of `Knetic/govaluate`, which was archived March 2025.
  Grammar and results are unchanged: the same operators, precedence,
  and built-in functions (`min`, `max`, `mod`, `pow`, `sqrt`, `floor`,
  `ceil`) behave the same, and `Undefined function <name>` still names
  the missing call. Four malformed-expression messages are now
  lowercase instead of capitalized: `unbalanced parenthesis`,
  `unexpected end of expression`, `unclosed string literal`, and
  `unclosed parameter bracket`. Hexadecimal literals such as `0x10`
  now parse, where they previously raised a token-transition error.

### Fixed

- `graft diff --unified` and `graft diff --side-by-side` no longer
  over-report changes on documents of 200 or more lines that repeat a
  common line often, such as a BOSH manifest's `enabled: true` entries.
  Above that size, the underlying `go-difflib` matcher's autojunk
  heuristic refused to anchor a match on any line occurring more than
  1% of the time, so a handful of real edits could render as most of
  the document being replaced. Autojunk is now disabled at both call
  sites.

## [1.40.1] - 2026-08-24

`graft merge` can now be told to leave off its leading `---` line, for
consumers that append the merged document to bytes of their own and
would otherwise get a second YAML document mid-file.

### Added

- `graft merge --no-doc-start` suppresses the leading `---\n`
  document-start line, restoring spruce's exact `merge` output shape
  for consumers that concatenate merge output after bytes of their own
  (Genesis's `.genesis/config`, where the marker opened a second YAML
  document Genesis could no longer read back). Also settable as
  `GRAFT_NO_DOC_START=1` for callers that invoke graft with a fixed
  flag set; an explicitly given flag wins over the environment in both
  directions. Default output is byte-identical to before. See
  [graft merge](docs/reference/cli.md#graft-merge).

## [1.40.0] - 2026-08-24

`graft --version` now names the build it came from, not just the release
number: the commit, build timestamp, Go toolchain, and platform follow
the version on the same line. Under a `spruce` name the byte-for-byte
spruce line still comes first, so Genesis's version probe reads what it
always did.

### Changed

- `graft -v`/`--version` now prints the commit, build timestamp, Go
  toolchain, and platform alongside the release:

  ```
  graft version 1.39.0 (commit: e6a24bc, built: 2026-08-24T22:05:31Z, go: go1.27.0, os/arch: darwin/arm64)
  ```

  Invoked through a `spruce`-named symlink or copy, the byte-for-byte
  spruce line (`spruce - Version 1.39.0`) comes first and graft's own
  line follows it, so Genesis's version probe still reads a compatible
  line. Any other invocation name now prints graft's line alone,
  where it used to echo that name in spruce's format. See [Version
  output](docs/reference/cli.md#version-output).

## [1.39.0] - 2026-08-24

Cycle errors now say where the cycle is: the block lists the merge
inputs and every operator on the loop with its file and line, ending
with the edge that closes it. A merge also fails now when two entries of
one list share a name and an operator sits beneath either of them,
rather than silently writing one operator's value into the wrong entry.

### Added

- Cycle errors now print the merge inputs and every operator on the
  cycle with its file and line. The last two lines of the block name the
  two files and lines whose edge closes the loop. See [the cycle
  detection reference](docs/reference/errors.md#cycle-detection) for the
  full shape.

- `errors.Is(err, graft.ErrDependencyCycle)` now answers true for a
  cycle surfaced by the merge path, which it did not before; it already
  answered true for one surfaced by `DependencyGraph.TopologicalSort`.
  `errors.As(err, &ce)`, with `var ce *graft.CycleError`, gives access to
  `Inputs` and `Nodes`.

### Changed

- A merge now fails when two entries of one list share a `name`, `key`,
  or `id` value and an operator appears beneath either of them. Such an
  operator has no address that distinguishes the entries, so it used to
  collide onto the first entry's slot: one operator's value was written
  into a different entry, the rest kept their raw operator text, and the
  merge exited 0. Lists that repeat a name without an operator beneath
  the duplicates merge as before. This is a deliberate divergence from
  spruce, which still produces the corrupt output silently. See
  [the errors reference](docs/reference/errors.md#ambiguous-entry-names).

### Fixed

- Aggregated error bodies are no longer color-processed a second time. An
  error message quoting document content that contains an `@X{...}`
  sequence is now printed verbatim instead of being stripped when color
  is off or turned into live ANSI when it is on.

## [1.38.0] - 2026-08-23

A follow-on to the theming release. The debugger REPL now colorizes the
line as it is typed, themes can be set from a config file as well as
from `--theme` and `GRAFT_THEME`, and the escape stripper that sanitizes
error text before it reaches the terminal now removes every escape byte
rather than only well-formed sequences.

### Added

- The debugger's `--theme`/`GRAFT_THEME` resolution gained a config-file
  tier: a `ui.theme` key in the first of `./graft.yaml`,
  `$HOME/.graft/config.yaml`, or `/etc/graft/config.yaml` sets the
  `graft debug`/`graft merge --interactive` theme when neither `--theme`
  nor `GRAFT_THEME` is set. Precedence is now flag, then env, then
  config file, then the `auto` default. This is a standalone,
  theme-only reader; it does not go through `--config` or activate any
  other configuration field. See [`graft debug`'s Colors and Themes
  section](docs/user-guide/cli/debug.md#colors-and-themes) for the full
  behavior.

- The `graft debug` REPL now colorizes the command line as it is typed,
  in a new `roleInput` style distinct from the `graft>` prompt's own
  style. `config theme <name>` restyles the in-progress line along with
  the prompt, so both switch palettes together.

### Fixed

- `ansi.StripEscapes` (used to sanitize error text such as `(( param ))`
  messages before it reaches the debugger's terminal output) now
  removes every ANSI/ECMA-48 escape byte, including ones that do not
  begin a recognized, properly terminated CSI/OSC/DCS/SOS/PM/APC
  sequence. Previously an unrecognized escape byte was left in place,
  which a crafted document value could exploit two ways: a doubled
  `ESC ESC \` let the second `ESC \` be consumed as an ordinary two-byte
  escape, leaving the first, unrecognized `ESC` to land directly against
  trailing OSC- or CSI-shaped text and form a live, terminal-honored
  escape sequence that was never a complete sequence in the source
  document; and a bare, unterminated introducer such as `ESC ]` reached
  the terminal unchanged, where it would swallow output up to the next
  BEL or string terminator as a title string. The escape byte is now
  always dropped; any text that followed it is kept as plain text, which
  has no terminal meaning without a genuine escape byte in front of it.

## [1.37.0] - 2026-08-23

A theming release. The debugger REPL gained themeable colorized
output: every category of session output now carries its own color,
with `dark`, `light`, `mono`, and an `auto`-detecting default that
reads the terminal's background. Color-off sessions (piped,
redirected, or `--no-color`) are guaranteed escape-free.

### Added

- `graft debug` and `graft merge --interactive` colorize every category
  of session output (paths, values, successes, warnings, errors, YAML
  dumps, and more), with the `graft>` prompt in a style reserved for it
  alone so no output line can be mistaken for the command line. A new
  root `--theme` flag (also settable with `GRAFT_THEME`) picks `dark`,
  `light`, `mono`, or the default `auto`, which detects the terminal's
  background and falls back to `dark`; `config theme [name]` switches
  the palette mid-session. `config` output never colors a value, so a
  live `vault.token` is never the only unstyled text on its line. See
  [`graft debug`'s Colors and Themes
  section](docs/user-guide/cli/debug.md#colors-and-themes) for the full
  behavior.

### Fixed

- `graft debug ... > out.txt`, run from a terminal, no longer leaks
  ANSI escape codes from engine-rendered error messages into the
  redirected file. Those errors carried their own coloring baked in
  before this release; the debugger now strips it at the boundary
  before writing to its own output, so a color-off session (piped,
  redirected, or explicitly `--no-color`) always emits zero escape
  bytes. Layout, wording, and ordering of color-off output are
  otherwise unchanged.

## [1.36.0] - 2026-08-23

A debugger release. The new `tree` command draws the document, or any
subtree of it, as a colorized box-drawing tree at the session's current
step, so structure is readable without paging through YAML. Annotation
flags fold provenance into the same view: which file set a value, and
what it looked like at each earlier step.

### Added

- The debugger gained a `tree` command: a colorized box-drawing tree of
  the current document at a path, with `--annotate`/`--history` showing
  per-path provenance up to the session's current step. Depth is capped
  with `--depth`, keys alone are listed with `--keys`, and `--no-color`
  drops the ANSI styling.

## [1.35.0] - 2026-08-21

A resilience release. A merge no longer has to be all-or-nothing:
`--defer-on-error` retries around failing operators, the `--skip-*`
flags defer whole secrets backends, and both leave re-mergeable
expressions in the output with the new exit code 3 marking a partial
document. The debugger gains the same adaptive loop plus prune
awareness, and several long-standing merge bugs (null overrides,
prune history, composed vault paths) are fixed.

### Added

- A global `--no-color` flag, available on every command, that disables
  ANSI color outright. It always wins, including over an explicit
  `--color`. The `--color` flag itself now takes `on`, `off`, or `auto`
  (bare `--color` means `on`), accepts the value with either `=` or a
  space, and lives on the root command, so any subcommand understands
  it. When neither flag is given, color resolves automatically: the
  `NO_COLOR` and `TERM=dumb` conventions are honored first, then
  whether the output stream is a terminal — stderr for diagnostics, and
  stdout for `graft diff`'s rendered output, so a redirected diff stays
  free of escape codes even from an interactive shell.

- `graft vaultinfo --resolve` performs live Vault lookups instead of
  the default offline scan, so paths composed from other vault-sourced
  values are reported fully concrete when a Vault is reachable. The
  flag is opt-in; without it vaultinfo never contacts Vault, even when
  one is configured and reachable.

- `graft debug` now accepts `--prune` and `--cherry-pick`, matching
  `merge --interactive`. While stepping, `output`, `export`, and
  `history` all show the document before those flags are applied, and
  a new `prune-report` REPL command lists what they would remove once
  the session is fully evaluated, so the views no longer disagree.

- A new `autodefer` command in `graft debug` runs the same adaptive
  defer-on-error loop from the current session state, folding each
  newly deferred path into the session's defer set with its
  root-cause reason, so `output`, `export`, `history`, and later
  stepping stay consistent. Manually deferred paths are respected and
  never re-attempted, a true cycle remains a hard failure with its
  original error, and `inspect` now lists the session's deferred
  paths with their reasons.

- `graft merge --defer-on-error` (alias `--adaptive`) retries a
  failing merge by wrapping failing operator expressions in
  `(( defer ))` and re-running until the document merges or stops
  making progress, so one unreachable backend no longer fails the
  whole document. Each deferred key is reported as a YAML comment in
  the output itself, attributed to its root-cause error rather than
  the cascade it triggered; `--report-deferred=beginning|inline|end|none`
  controls placement, defaulting to a block at the top. A data-flow
  cycle remains a hard failure with its original error, and a merge
  with nothing to defer produces byte-identical output to a plain
  merge. Any merge whose output contains deferred expressions,
  whether from `--defer-on-error` or the skip-backend flags below,
  exits with the new code 3, so scripts can tell a partial document
  from a complete one even with reporting silenced; `REDACT=1` still
  exits 0. One known limitation, shared with `(( defer ))` itself: a
  value that embeds a deferred expression mid-string, such as a
  `(( concat ))` of one, is emitted as plain text and is not
  re-evaluable on a later merge.

- `graft merge` accepts `--skip-vault`, `--skip-aws`, and
  `--skip-nats`, one flag per secrets backend and freely combinable.
  A skipped backend's operator calls — `(( vault ))`, `(( vault-try ))`,
  `(( awsparam ))`, `(( awssecret ))`, and `(( nats ))` — are left
  intact in the output, exactly as if wrapped in `(( defer ))`, with
  `:nocache` and `@target` modifiers preserved, so the document can be
  merged again once the backend is reachable. Values composed from a
  deferred lookup, such as a `(( grab ))` of a skipped vault value,
  defer along with it instead of erroring. OpenBao speaks the Vault
  API through the same operator, so `--skip-vault` covers it. The
  `REDACT` environment variable is unchanged and still substitutes
  `REDACTED`; when both are given, `REDACT` wins. A skip-flag merge
  that actually deferred something exits 3 and participates in
  `--report-deferred`, with the skip flag named as the reason; one
  with nothing to skip exits 0 as usual. Library callers get
  the same choice through the new `WithRedact` engine option, which
  pairs with the existing `WithSkipVault`, `WithSkipAws`, and
  `WithSkipNats` options to pick redaction over deferral.

### Changed

- `graft merge` now begins its output with a `---` document-start
  line, so the result can be inlined into or concatenated with other
  YAML documents without hand-editing. The same applies to the files
  `graft fan --output-dir` writes; fan's stdout already carried the
  marker per document. This is a graft addition, not spruce parity —
  spruce's `merge` emits bare YAML — and it is invisible to anything
  that re-parses the output, including every Genesis pipeline in the
  compat contract. `graft json`, `graft vaultinfo`, and `graft diff`
  are unchanged, and the output cache never replays entries written
  before this change.

- Deleting a list entry that is not there is no longer an error. A
  `(( delete "name" ))` or `(( delete <value> ))` whose target is
  absent from the base list now merges through silently, so an overlay
  can say "make sure `cflinuxfs2` is gone" without caring whether it
  was ever present. This is a deliberate divergence from spruce, which
  rejects the merge. Deleting from an empty list is likewise a no-op,
  and an overlay list containing only delete markers no longer
  materializes the key at all when the base never had it — a base
  without `features:` stays without it, while a base with
  `features: []` keeps its empty list. `(( insert ))` with a missing
  anchor and out-of-range index operations still error as before.

- `(( insert after "x" ))` and `(( insert before "x" ))` now work on
  simple lists, anchoring on the entry whose value is `x`; on lists of
  maps the anchor still matches the `name` key (or the key given
  explicitly). Comparison is by string, the first match wins, and a
  missing anchor is still an error, since an insertion point is a
  positional claim. Spruce rejects the named form on scalar lists
  outright with a key-merge error, so this is a deliberate divergence,
  companion to delete-by-value. Alongside it, the duplicate check for
  named inserts now covers the first list entry: an inserted entry
  colliding with it used to slip through and duplicate silently, a
  bug shared with spruce.

### Fixed

- An argument-bearing `(( delete ... ))` marker outside a list is now
  rejected with `inappropriate use of (( delete )) operator outside of
  a list` instead of surviving the merge as literal text. The marker
  only has meaning as a list entry; used as a map value over a scalar,
  map, or absent key, both merge paths used to copy the marker string
  into the output as data. Both paths now produce the identical error,
  whichever document position carries the marker, including the first
  file. Spruce rejects the same input too, from its evaluation phase
  with different wording, so no valid spruce document is affected. The
  bare `(( delete ))` form keeps its spruce-parity passthrough as
  literal text.

- An unregistered operator call with arguments now passes through the
  merge intact. The passthrough rendered every non-literal argument as
  `...`, so `(( bogus foo ))` came out as `(( bogus ... ))`, corrupting
  the expression for any later merge that does know the operator.
  Arguments now round-trip as their real source text: references by
  path, environment variables as `$NAME`, literals quoted, nested
  calls and `||` alternatives recursed.

- A key explicitly overridden to null is kept as a null, matching
  spruce. The simple-merge fast path used to read a nil overlay value
  as "delete this key", so `b: null` in an overlay silently removed
  `b` — but only for an existing map key, and only when the documents
  happened to route through the fast path; new keys, list elements,
  and any merge involving an array operator, prune, or sort already
  preserved the null. Both merge paths now agree, and `--history`
  credits the overlay file instead of rendering the change as
  `<pruned>`. Anything that relied on `key: null` as an undocumented
  delete idiom will now see the key survive with a null value; the
  supported way to remove a key remains `--prune` or `(( prune ))`.

- Merge history now reports keys removed by a `(( prune ))` operator.
  The operator queues its path inside the engine, so history's
  per-file replays only saw the key vanish as a nil value, rendering
  `~` — indistinguishable from a key legitimately set to null. History
  entries now carry an explicit removed flag: `Final` prints
  `<pruned>`, `--show-changes` counts the key as removed rather than
  changed, and `--trace-path` shows the marker at the step where it
  arrived. A key set to an explicit YAML null still renders `~`. Also
  fixed alongside: a post-phase history entry was labeled `<pruned>`
  even when it was a parent map that merely shrank; only genuinely
  removed paths carry the label now.

- `graft vaultinfo` no longer reports corrupted keys when a vault path
  is composed from another vault-sourced value. The offline scan skips
  lookups and used to substitute the literal `REDACTED`, which then
  leaked into composed paths as `secret/paths:REDACTED`, a key that
  does not exist. A skipped lookup now leaves a symbolic reference in
  its place, so the same document reports
  `secret/paths:<secret/paths:root>`, naming the lookup the segment
  comes from. This covers `vault-try` too. Document values themselves
  are unchanged: `REDACT=1 graft merge` output still reads `REDACTED`,
  and fixtures without composed paths are byte-identical. The symbolic
  form follows the value through `(( grab ))` as well: an alias of a
  redacted lookup, a chain of aliases, or an inline `(grab ...)`
  argument all report the composed key symbolically instead of
  corrupting it with the flat text. A path built with `(( concat ))`
  remains the known limitation and still shows `REDACTED`.

- `NO_COLOR` and `TERM=dumb` are honored again. The environment checks
  ran at startup but the command-line color handling then overwrote
  their result, so graft colored its diagnostics anyway. The precedence
  is now: an explicit `--color`/`--no-color` first, then the
  environment, then terminal detection.

### Documentation

- Documented building a Vault path from another Vault lookup — a
  `(( vault ))` whose path embeds a `(( grab ))` of a value that is
  itself fetched from Vault — with a regression test and fixture
  (`assets/vault/self-reference.yml`) pinning the resolution order.
  `vaultinfo` reports such composed paths with symbolic references,
  per the fix above.

- Added a Delete-if-Present section to the array merging guide covering
  the scalar-list delete semantics above, with the empty-list,
  absent-key, and mixed-overlay cases spelled out.

## [1.34.1] - 2026-08-20

### Fixed

- A `(( prune ))` that overwrote a value an earlier document had set left
  the marker in place instead of queueing the path and keeping the value.
  Anything reading that path, such as `(( grab ))`, then read the literal
  `(( prune ))` text rather than the value, and under `--skip-eval` the
  marker reached the output. Multi-document files felt this most, since
  each document is an overlay on the ones before it. Spruce queues the
  path and leaves the earlier value in place for the rest of the merge;
  graft now does the same, including for a `(( prune ))` merged in by
  `(( inject ))`.

## [1.34.0] - 2026-08-19

### Added

- `graft debug` now runs its prompt through a real line editor when it is
  attached to a terminal. Up and Down recall earlier commands, Ctrl+R
  searches them, and Tab completes command names, document paths from the
  tree at the current step, set breakpoints for `unbreak`, and the known
  keys for `config`. Recall persists in `~/.graft/debug_history`, created
  readable only by its owner, and a line that sets a secret such as
  `config vault.token` is kept out of it. Piped and redirected input is
  read exactly as before.

### Fixed

- `graft debug`'s `history` command now applies the session's deferred
  paths, as `step` and `continue` already did. Previously an operator the
  session could not resolve, such as an unreachable Vault path or an
  unfilled `(( param ))`, aborted the recompute that history tracking
  depends on, so `history` reported that operator's error for every path
  asked about, including unrelated ones. Deferring the offending path had
  no effect because the command rebuilt the merge without consulting the
  deferred set.

### Documentation

- Added [Inspecting a Merge](docs/examples/inspecting-a-merge.md), a
  walkthrough that debugs a failing merge from its first symptom to a
  full answer, with runnable fixtures in `examples/inspecting-a-merge/`.

- Documented how `REDACT` lets a whole debug session tolerate unreachable
  Vault paths, and how `graft diff` decides whether to color its output.

## [1.33.0] - 2026-08-17

A performance release. Output is byte-for-byte identical to 1.32.2
across the full compatibility corpus — every change below was gated in
CI on producing the exact stdout, stderr, and exit code of the previous
release — but merges are much faster: a heavy Genesis-style merge (one
large manifest plus 45 overlays) drops from 1.77 s to 0.23 s, and to
about 30 ms on a repeat run with the new persistent cache enabled.
The same merge takes spruce about 1.25 s.

### Added

- Persistent merge cache (opt-in)

  Set `GRAFT_CACHE_L2_ENABLED=true` (or `cache.l2_enabled: true`) and
  graft caches work across invocations on disk, in two layers. The
  output layer replays a previous run's exact stdout and stderr when a
  merge is repeated with byte-identical inputs, identical flags, and
  the same graft version — only *pure* invocations are stored, so any
  operator that consults an external system (`vault`, `awsparam`,
  `awssecret`, `nats`), the filesystem (`file`, `load`), the
  environment (`raw_env`, `$VAR`), or randomness (`shuffle`), and any
  control-flow document, disqualifies a run from output caching. The
  parse layer stores each document's parsed tree keyed by its content
  hash, so runs that miss the output layer still skip re-parsing
  unchanged documents. Keys hash content, never paths or mtimes, so
  Genesis-style temp files hit across runs and any edit misses.

  A cached result is guaranteed byte-identical to an uncached run; a
  new CI gate (`scripts/cache-identity.sh`) proves this across the
  whole example corpus on every push. Debug and trace runs bypass the
  cache, and cache trouble (unwritable directory, corrupt entry) is
  never an error. Entries live under `GRAFT_CACHE_L2_PATH`, defaulting
  to the OS user cache directory (`~/.cache/graft` on Linux,
  `~/Library/Caches/graft` on macOS) — an empty `cache.l2_path` no
  longer fails validation. Entries expire after seven days as
  housekeeping. See [Caching](docs/features/extras.md#caching).

- `graft cache stats` and `graft cache clear` subcommands

  Report per-layer entry counts and sizes for the persistent cache,
  and drop all stored entries.

### Changed

- The merge pipeline is roughly 7.5× faster on operator- and
  document-heavy workloads, independent of any caching: merge-phase
  regexes are compiled once, the two post-parse compatibility walks are
  fused into one, string screening happens at the byte level before
  expensive quote and array probing, overlays merge into the base
  in-place instead of deep-copying it, parse fan-out is bounded to the
  available cores, and costly debug dumps are gated on the debug flag.
  With this release a plain uncached `graft merge` outruns spruce
  about 5× on heavy inputs.

- Parallel evaluation hardening: an explicit
  `GRAFT_FEATURE_PARALLEL=false` now disables parallel evaluation even
  though the config default is `true` (either kill switch set to
  `false` wins), warning suppression is race-free under concurrent
  workers, and the scheduler panics loudly if its single-threaded
  dependency computation is ever entered concurrently instead of
  silently corrupting dependency edges.

### Changed

- **Breaking:** top-level bare references are no longer implicitly
  grabbed. `x: (( meta.name ))` now passes through the merge verbatim
  as a BOSH/CredHub placeholder, matching spruce; write
  `x: (( grab meta.name ))` to resolve it. Bare references in operand
  position (`(( env == "production" ))`) still evaluate. Bundled
  examples were updated to use explicit `grab`.

### Fixed

- BOSH/CredHub variable placeholders now survive a merge byte-for-byte:
  tight placeholders (`((cf_admin_password))`) are no longer re-spaced,
  and unparseable placeholder text such as
  `((genesis-entombed/uaa_ssl--key--fe75a2d0))` and
  `((/dns_healthcheck_tls.ca))` passes through untouched instead of
  failing the merge. Expressions starting with a registered operator
  still report parse errors.
- The vault backend now detects KV v2 mounts via
  `sys/internal/ui/mounts` (with per-mount caching), inserting the
  `data/` path segment v2 reads require and unwrapping the v2 response
  envelope, matching spruce's vaultkv behavior. Reads against
  KV v2-mounted secrets engines previously failed with
  "Invalid path for a versioned K/V secrets engine".
- Strings that cannot be written as plain YAML scalars for syntax
  reasons (e.g. `*.uaa.((system_domain))`) are now emitted
  single-quoted like spruce, instead of double-quoted. Type-lookalike
  strings (`"1.0"`, `"yes"`, `"null"`) keep double quotes, also
  matching spruce.
- Reference paths accept `+` inside a segment when followed by an
  identifier character (`meta.__vaultified.haproxy_ssl+certificate`),
  as produced by Genesis's vaultified manifests; `+` before a digit
  remains arithmetic.

## [1.32.1] - 2026-08-14

### Fixed

- `(( file ... ))` now fails with spruce's exact error text when the
  file cannot be read (`tried to read file <path>: could not be read -
  <os error>`) and when the argument resolves to a map or list
  (`tried to read file <arg>, which is not a string scalar`), instead
  of surfacing the raw Go error or trying to open the stringified
  collection as a filename.

## [1.32.0] - 2026-08-13

Closes the last five tracked entries in the
[known-gaps register](docs/spruce/known-gaps.md) and the ordering
component of the sixth: map keys now encode in spruce's order. Three
open entries remain in the register — the narrowed
mixed-key-type-map-encoding-order entry (key typing, quoting, and
label differences only) and two newly recorded divergences
(y-n-boolean-values-not-coerced, stringify-block-scalar-style).

### Added

- `raw_env` operator

  `(( raw_env $NAME ))` resolves an environment variable to its raw
  string value, bypassing the YAML type coercion normal `$NAME`
  substitution applies: `PORT=8080` stays the string `"8080"`. A
  set-but-empty variable is a valid empty string; an unset one errors.
  Semantics and error strings match spruce byte for byte. This was the
  last spruce operator missing from graft.

- `:nocache` expression modifier

  `(( vault:nocache "secret/db:password" ))` makes that single call
  bypass the per-run backend cache in both directions — it never reads
  a cached value and never writes one — while plain calls keep sharing
  the cache under unchanged keys. Honored by `vault`/`vault-try`,
  `awsparam`, `awssecret`, `nats`, and registry-registered custom
  backends; inert on operators without a backend cache. Composes with
  targets as `(( vault:nocache@prod ... ))`. An unknown modifier is a
  parse error. See
  [Expression Modifiers](docs/reference/expression-modifiers.md).

- `graft.QuickMerge` and `graft.QuickMergeFiles` library functions

  One-call conveniences that merge YAML strings or files left to right
  with full operator evaluation and return the marshaled YAML output.

- Wildcard history path filters

  `HistoryFilter.Path` now matches with graft's wildcard grammar
  (`*`, `**`, `[N]`, `[*]`, `[key=value]`) and segment-aware prefix
  matching, instead of literal string comparison.

### Changed

- Map keys are ordered like spruce on every YAML emit

  Behavior change: graft used to sort map keys purely
  lexicographically on encode (`item10` before `item9`, `10` before
  `2`). It now uses a port of spruce's comparator
  (`pkg/graft/keysort.go`): numeric-looking keys sort first,
  numerically, followed by string keys in spruce's natural order —
  digit runs compare numerically, non-letters sort before letters,
  uppercase before lowercase. String-only key sets are byte-identical
  to spruce; bare-numeric key sets match position-for-position (graft
  keys stay quoted strings, spruce's stay bare and typed). Pinned by
  the byte-exact runner `tests/spruce-compat/run-key-order.sh`.
  Residual divergences are documented in
  [known gaps](docs/spruce/known-gaps.md#mixed-key-type-map-encoding-order).

- `Document.ToYAML` and `DefaultEngine.ToYAML` route through
  `MarshalYAML`

  Library change: both now produce the same bytes as the CLI for the
  same tree, gaining the spruce-compatible key ordering and the
  special-float quoting guard (a string value like `".nan"` used to
  leave the library surface unquoted and silently re-parse as a
  float). History YAML (`History().ToYAML`) intentionally keeps
  goccy's lexicographic ordering: it is a graft-only diagnostic
  surface with no spruce counterpart, and its DTO structs hold map
  fields a tree-walk cannot reach.

- `(( stringify ))` serializes through the shared marshal

  Stringified subtrees carry the same spruce-compatible key order as
  every other YAML emit. The outer scalar's presentation still
  differs from spruce (quoted flow scalar vs literal block; see
  [known gaps](docs/spruce/known-gaps.md#stringify-block-scalar-style)).

### Fixed

- Dangling or mistyped `(( sort ... ))` markers now fail the merge

  A queued sort whose path no longer resolves after the merge (for
  example, because a prune removed it) or resolves to a non-list value
  now fails with exit code 2 and spruce's exact error text, instead of
  silently passing the document through unsorted. Sorting also now runs
  after all pruning (including `--prune` flags) and before
  cherry-picking, matching spruce's post-processing order, and
  `--skip-eval` follows the identical path. Behavior change: documents
  that previously merged successfully with a dangling or mistyped sort
  marker now fail, exactly as they do under spruce.

## [1.31.1] - 2026-08-13

Release-engineering release: no code changes to the CLI or library beyond
the version string.

### Added

- Homebrew tap distribution

  `brew install --cask fivetwenty-io/tap/graft` installs the binary and
  shell completions. The cask in
  [fivetwenty-io/homebrew-tap](https://github.com/fivetwenty-io/homebrew-tap)
  is generated and pushed automatically on each release.

- Signed and notarized macOS binaries

  The darwin release binaries carry a FiveTwenty Inc. Developer ID
  signature and Apple notarization, so Gatekeeper accepts them on first
  launch (previously the quarantined ad-hoc-signed binaries were killed
  outright on Apple Silicon).

- Debian and RPM packages, FreeBSD builds (amd64/arm64), and bash, zsh,
  and fish completions in every archive.

### Changed

- Releases are built and published by GoReleaser. Archive names changed
  from `graft-<version>-<os>-<arch>` to `graft_<version>_<os>_<arch>`,
  and the checksum file from `graft-<version>-checksums.sha256` to
  `graft_<version>_SHA256SUMS`.

## [1.31.0] - 2026-08-12

The library API release: `pkg/graft` is now a first-class Go library. The
CLI surface and the genesis/spruce stderr contract are unchanged and
byte-identical to 1.30.0, except for the `-v` dispatch fix noted under
Fixed.

### Added

- Parsing and merging entry points

  `Engine.ParseFile`, `ParseReader`, `ParseMultiDocFile`, and
  `ParseGoPatch` (with `DetectArrayRoot`, `RootIsArrayError`,
  `NewRootIsArrayError`, `IsArrayError`) replace the former stubs.
  `MergeFiles` and `MergeReaders` return a builder that carries load
  errors to `Execute()` instead of a nil builder that panicked.
  `MergeBuilder.Base`, `Overlay`, and `OverlayFile` compose document
  sources onto a chain.

- Document conveniences and sentinel errors

  Checked getters `String`, `Int`, `Int64`, `Float64`, `Bool`, plus
  `Has`, `Paths`, `SortKeys`, and `ToJSONIndent` on `Document`.
  `ErrNotFound`, `ErrTypeMismatch`, and `ErrInvalidPath` sentinels work
  with `errors.Is` against getter, `Set`, and `Delete` failures
  (`NewValidationErrorWithCause` carries the chain; `Error()` strings
  are unchanged). `MultiError` gained `Unwrap() []error`, so `errors.Is`
  and `errors.As` see through aggregated evaluation errors.

- Diff API

  `DiffResult`, `Change`, `ChangeType`, `DiffOptions` (including
  `IgnoreArrayOrder` and `IgnoreWhitespace`), `DiffDocuments`, renderers
  `WriteSideBySide`, `WriteUnified`, `WriteChangeList`, `WriteMergeTree`,
  and `Engine.Diff`/`DiffWithOptions`.

- Engine options and runtime reconfiguration

  `Option` alias, `WithCacheSize`, `WithCacheTTL`, `WithCacheDisabled`,
  `WithOperators`, `WithTraceOutput`, `WithTraceLevel` (with
  `TraceLevel`), and `DefaultEngine.Configure` for applying an option
  delta to a live engine with validate-before-mutate semantics.
  `WithLogger`, `WithDebugLogging`, and `WithYAMLCompat` are now
  functional. `Engine.ToYAML`, `ToJSON`, and `ToJSONIndent` evaluate and
  serialize instead of returning a not-implemented error; they resolve
  the document in place (pass `doc.Clone()` to keep the original).

- Post-processors

  The open `PostProcessor` interface, `WithPostProcessors` (engine-wide
  or per builder), built-ins via `NewPruner`, `NewCherryPicker`,
  `NewKeySorter`, and `NewSecurityRedactor`; processors run at the tail
  of `Execute()` after evaluation, pruning, and cherry-picking.

- Merge history

  `History`, `HistoryEntry`, `HistoryConfig`, `MergeBuilder.TrackHistory`,
  `Document.History`, `WithHistoryTracking`, `WithHistoryConfig`, and
  `HistoryFilter.Limit`. History is engine-scoped, off by default, and
  near-free when off. List-element mutations and the interior of newly
  added nested subtrees are not recorded; the docs state every gap.

- Custom backends (behind a feature flag)

  `Backend` and `TargetedBackend` with per-engine registration
  (`RegisterBackend`, `GetBackend`, `ListBackends`, `UnregisterBackend`,
  `WithBackend`), retry/cache/audit wrapping (`RetryConfig`, `TLSConfig`,
  `BackendCache`, `AuditLogger`), `BackendError`, `ErrBackendNotFound`,
  and `SequentialGetBatch`. Gated by `GRAFT_FEATURE_BACKEND_REGISTRY`
  (default off; behavior with the flag off is byte-identical). The
  vault, vault-try, awsparam, awssecret, and nats operators consult the
  registry when enabled, falling back to the built-in backends.
  `WithVault`/`WithVaultTarget` and `WithAWS`/`WithAWSTarget` register
  real SDK-backed implementations from a config struct.

- Testing support

  `NewMockEngine` (seeded in-memory vault/awsparam/awssecret/nats
  lookups with call recording), `OperatorFunc`, and `NewTestEvaluator`.

- Dependency graph and expression traversal

  `DependencyGraph`, `OperatorRef`, `EvalWave`, `BuildEvalPlan`,
  `DefaultEngine.BuildDependencyGraph` and `EvaluateParallel` (with
  `ErrNoWorkerPool`, `ErrInvalidEvalPlan`, `ErrDependencyCycle`) as a
  read-only projection of the live evaluation orderings; `Walk`,
  `Visitor`, and `Accept` over `Expr` with a `VisitOther` catch-all for
  forward compatibility.

- `EngineOf` nil-safe accessor for evaluator-attached engines, and
  `WithBackendRegistry` to toggle the backend feature flag without
  importing internal packages.

### Changed

- `Document.Prune` is variadic: `Prune(keys ...string)` (was
  `Prune(key string)`). Single-argument call sites compile unchanged.
- `NewEngine()` and `CreateDefaultEngine()` share one default
  configuration: 10000-entry cache, 4 max concurrent workers,
  alphabetical dataflow order (previously 1000/10 on one path).
- Engine-local operator registration is real: `RegisterOperator` on an
  engine affects that engine's evaluation everywhere, including
  control-flow expansion and nested dependency analysis. The exported
  `ControlFlowExpander` hook now receives the engine.
- Merge history records changes under full dotted paths (`meta.key`),
  not bare immediate keys.
- A zero-document merge runs post-processors and history attachment;
  with `WithCherryPick` it now returns the same error a non-empty merge
  does instead of an empty document.
- `Document`, `Engine`, `MergeBuilder`, and `DiffResult` are documented
  as closed interfaces: methods may be added in minor releases;
  implement `PostProcessor`, `Backend`, and `Visitor` instead.

### Deprecated

- `WithMaxWorkers` — use `WithConcurrency` (functionally identical).
- `WithVaultClient`, `WithVaultConfig`, `WithVaultSkipTLS`, and the
  `VaultClient` interface — never had an effect; use `WithVault` or
  environment variables.
- `WithAWSConfig`, `WithAWSProfile`, `WithAWSRegion` — never had an
  effect; use `WithAWS` or environment variables.
- `WithMemoryPools` — sets a feature flag nothing reads.

### Removed

- The never-wired copy-on-write tree types and their helpers:
  `COWNode`, `COWTree`, `COWEvaluator`, `EnhancedMigrationHelper`,
  `COWTreeFactory`, `COWPerformanceMonitor`, `COWTreeComparator`, their
  constructors, and the `ThreadSafeTree`/`TreeTransaction` interfaces
  and `WorkerPool` type they were the only implementors of. Nothing in
  graft outside their own tests ever constructed them; they were not
  the mechanism behind parallel evaluation. These symbols predate
  `pkg/graft` being a documented library surface (this release is the
  first to declare one), which is why their removal ships in a minor
  version.

### Fixed

- Pre-verb version flag precedence

  A version flag placed before the verb now wins over the subcommand,
  matching spruce: `graft -v merge ...` prints the version and exits 0
  before dispatch (previously the flag was silently ignored and the
  subcommand ran). Placed after the verb, the flag is still ignored
  and the verb runs; spruce instead treats a post-verb `-v` as a
  filename and exits 2. A pre-verb `-v` also skips `--color` and
  `--config` validation, so it now exits 0 where a bad value
  previously exited 1. The version line has always echoed the invoked
  name (`os.Args[0]`), so a spruce-named symlink or copy reports
  itself as `spruce` to genesis's version gate; that behavior is now
  pinned by tests.

## [1.30.0] - 2026-08-11

### Added

- Spruce drop-in parity

  The CLI surface, flags, exit codes, and stderr contract match spruce closely
  enough for graft to replace a `spruce` binary on `$PATH`, including under
  Genesis. Parity is covered by the `spruce-compat` test harnesses: a
  golden-output suite, an operator matrix, and an end-to-end Genesis drop-in
  check. Remaining known divergences are tracked in
  [docs/spruce/known-gaps.md](docs/spruce/known-gaps.md).

- YAML 1.1 compatibility layer

  Normalizes the YAML 1.1 behaviors that spruce relied on, so documents
  written for spruce parse and render the same way under graft's YAML 1.2
  parser.

- Configuration via `GRAFT_*` environment variables and a config file

  A `--config` flag loads a YAML configuration file; `GRAFT_*` environment
  variables override its values. Covers engine, cache, parallelism, logging,
  and metrics settings.

### Changed

- Parallel operator evaluation is enabled by default

  Operators are scheduled in dependency waves; within a wave,
  order-sensitive operators (such as `static_ips`) run one at a time,
  the rest run their work (including Vault/AWS/NATS calls)
  concurrently, and results are applied to the document tree serially
  in a fixed order. Set `GRAFT_PARALLEL_ENABLED=false` to fall back to
  serial evaluation.

[1.49.3]: https://github.com/fivetwenty-io/graft/releases/tag/v1.49.3
[1.49.2]: https://github.com/fivetwenty-io/graft/releases/tag/v1.49.2
[1.49.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.49.1
[1.49.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.49.0
[1.48.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.48.1
[1.48.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.48.0
[1.47.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.47.0
[1.46.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.46.0
[1.45.2]: https://github.com/fivetwenty-io/graft/releases/tag/v1.45.2
[1.45.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.45.1
[1.45.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.45.0
[1.44.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.44.1
[1.44.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.44.0
[1.43.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.43.1
[1.43.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.43.0
[1.42.5]: https://github.com/fivetwenty-io/graft/releases/tag/v1.42.5
[1.42.4]: https://github.com/fivetwenty-io/graft/releases/tag/v1.42.4
[1.42.3]: https://github.com/fivetwenty-io/graft/releases/tag/v1.42.3
[1.42.2]: https://github.com/fivetwenty-io/graft/releases/tag/v1.42.2
[1.42.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.42.1
[1.42.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.42.0
[1.41.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.41.0
[1.40.2]: https://github.com/fivetwenty-io/graft/releases/tag/v1.40.2
[1.40.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.40.1
[1.40.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.40.0
[1.39.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.39.0
[1.38.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.38.0
[1.37.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.37.0
[1.36.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.36.0
[1.35.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.35.0
[1.34.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.34.1
[1.34.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.34.0
[1.33.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.33.0
[1.32.2]: https://github.com/fivetwenty-io/graft/releases/tag/v1.32.2
[1.32.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.32.1
[1.32.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.32.0
[1.31.1]: https://github.com/fivetwenty-io/graft/releases/tag/v1.31.1
[1.31.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.31.0
[1.30.0]: https://github.com/fivetwenty-io/graft/releases/tag/v1.30.0
