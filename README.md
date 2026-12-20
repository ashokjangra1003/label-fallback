# Label Fallback

Preview which translation shoppers will see when localized product names are missing.

**Go 1.22+** · Standard library · Fallback chains

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a fallback to English. To try your own data, send one JSON object to standard input.

```json
{"locales":["th","en"],"items":{"A":{"th":" ","en":"Tea"},"B":{"th":"ชา"}}}
```

The result is written to standard output.

```json
{"A":{"locale":"en","text":"Tea"},"B":{"locale":"th","text":"ชา"}}
```

## How it works

For each SKU, use the first nonblank translation in the supplied locale chain. Report both the chosen locale and label. An empty result marks a listing with no usable translation. Match locale tags exactly.

Read [the implementation](labels.go) and [the test cases](labels_test.go) together. The tests also cover an untranslated item and no preferences. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Generate a separate translation worklist for missing primary labels.
