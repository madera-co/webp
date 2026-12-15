## webp

Madera's fork of [gen2brain/webp](https://github.com/gen2brain/webp), which is archived. The fork adds `Encoder`, which keeps one libwebp instance across encodes (see below). The module path is `github.com/madera-co/webp`.

Go encoder/decoder for [WebP Image File Format](https://en.wikipedia.org/wiki/WebP) with support for animated WebP images.

Based on [libwebp](https://github.com/webmproject/libwebp) compiled to [WASM](https://en.wikipedia.org/wiki/WebAssembly) and transpiled to pure Go with [wasm2go](https://github.com/ncruces/wasm2go) (CGo-free).

The library will first try to use a dynamic/shared library (if installed) via [purego](https://github.com/ebitengine/purego) and will fall back to the transpiled Go.

For a pure Go alternative, see [vpx](https://github.com/gen2brain/vpx), a WebP and VP8 decoder and encoder with SIMD support, no CGo/WASM and no dependencies.

### Build tags

* `nodynamic` - do not use dynamic/shared library (use only the transpiled Go)


### Encoder

Without a system libwebp, `Encode` makes a new libwebp instance for each image and discards it. The instance's memory grows by copying until it holds the image, so encoding many images allocates that memory again for each one. An `Encoder` keeps its instance:

```go
e := webp.NewEncoder() // one per goroutine: not safe for concurrent use
for _, img := range images {
	if err := e.Encode(w, img, webp.Options{Quality: 75}); err != nil {
		return err
	}
}
```

For a 960×960 image, `Encode` allocates ~21 MB per call and a reused `Encoder` ~0.6 MB (`go test -tags nodynamic -bench Encode`).
