### taffy

[![CI](https://github.com/zerocgo/taffy/actions/workflows/ci.yml/badge.svg)](https://github.com/zerocgo/taffy/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zerocgo/taffy.svg)](https://pkg.go.dev/github.com/zerocgo/taffy)

Zero-`cgo` Go bindings for [`taffy`](https://github.com/DioxusLabs/taffy) powered by [`scarf`](https://github.com/ekesti/scarf).

Computes CSS Flexbox, Grid, and Block UI layouts, including Go-side custom leaf measurement callbacks for text wrapping and intrinsic media sizing, with `CGO_ENABLED=0` across 64-bit `linux`, `darwin`, and `windows` (`amd64` and `arm64`).

#### Usage

```sh
go get github.com/zerocgo/taffy
```

```go
tree := taffy.NewTree()
defer tree.Close()

aStyle := taffy.DefaultStyle()
aStyle.FlexGrow = 1
aStyle.Height = taffy.Px(40)

bStyle := taffy.DefaultStyle()
bStyle.FlexGrow = 2
bStyle.Height = taffy.Px(40)

// Batch-create leaf nodes in a single FFI call:
leaves, err := tree.NewLeaves([]taffy.Style{aStyle, bStyle})
if err != nil {
	log.Fatal(err)
}

rootStyle := taffy.DefaultStyle()
rootStyle.Width = taffy.Px(310)
rootStyle.GapWidth = taffy.LenPx(10)
root, err := tree.NewWithChildren(rootStyle, leaves)
if err != nil {
	log.Fatal(err)
}

if err := tree.ComputeLayout(
	root,
	taffy.AvailableSpaceDefinite{Value: 310},
	taffy.AvailableSpaceMaxContent{},
); err != nil {
	log.Fatal(err)
}

// Batch zero-copy layout reads directly into a caller-allocated Go slice:
var layouts [2]taffy.Layout
if _, err := tree.LayoutsInto(leaves, layouts[:]); err != nil {
	log.Fatal(err)
}
```

#### Custom Leaf Measurement (Text Wrapping / Intrinsic Images)

Attach a `uint64` context tag to measured leaves with `NewLeafWithContext` (or `SetNodeContext`) and pass a `MeasureFunc` (or `MeasureFuncFn`) to `ComputeLayoutWithMeasure`. Regular leaves without context skip the callback completely.

```go
textNode, err := tree.NewLeafWithContext(taffy.DefaultStyle(), 1)
if err != nil {
	log.Fatal(err)
}

measure := taffy.MeasureFuncFn(func(
	nodeID uint64,
	knownWidth, knownHeight *float32,
	availableWidth, availableHeight taffy.AvailableSpace,
) taffy.Size {
	// Measure wrapped text or intrinsic media for nodeID.
	return taffy.Size{Width: 120, Height: 40}
})

if err := tree.ComputeLayoutWithMeasure(
	root,
	taffy.AvailableSpaceDefinite{Value: 200},
	taffy.AvailableSpaceMaxContent{},
	measure,
); err != nil {
	log.Fatal(err)
}
```

#### CSS Grid & Box Properties

- **Grid**: set `Display: taffy.DisplayGrid`, `GridTemplateColumns` / `GridTemplateRows` (`> 0` maps to `fr`, `<= 0` maps to `auto`), `GridAutoFlow` (`taffy.GridAutoFlowRow`, `taffy.GridAutoFlowColumn`, `taffy.GridAutoFlowRowDense`, `taffy.GridAutoFlowColumnDense`), and item placement via `GridColumnStart`, `GridColumnSpan`, `GridRowStart`, `GridRowSpan` (`0` = `auto`).
- **Positioning & Box Model**: `Position: taffy.PositionAbsolute` with `Inset: taffy.InsetRect{...}`, `BoxSizing` (`taffy.BoxSizingBorderBox` / `taffy.BoxSizingContentBox`), `OverflowX` / `OverflowY`, `ScrollbarWidth`, `AspectRatio: taffy.AspectRatio(16.0 / 9.0)`, `AlignSelf`, and `AlignContent`.
- **Batch Mutations**: `NewLeaves([]taffy.Style)` and `SetStyles([]taffy.NodeStyleUpdate)` reduce FFI round-trips for large UI trees.

#### Benchmarks

Measured on Linux `amd64` (Ryzen 7 PRO 8840HS, Go 1.27.3 `CGO_ENABLED=0`, release `cdylib` with `lto = "fat"`, reproducible via `just bench`):

| Workload | Time/op | Go Heap Allocs |
| --- | ---: | ---: |
| 100-node flexbox tree (`ComputeLayout` + `LayoutsInto`) | `5.23 µs` | `4 B` (`1 alloc`) |
| 500-node flexbox tree (`ComputeLayout` + `LayoutsInto`) | `28.7 µs` | `4 B` (`1 alloc`) |
| 100-node readback (`LayoutsInto`) | `1.22 µs` | `0 B` (`0 allocs`) |

### License

[MIT](LICENSE). Made by [Ray](https://github.com/so1ve) & [Ekesti Labs](https://github.com/ekesti) with ♥️
