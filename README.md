### taffy

[![CI](https://github.com/zerocgo/taffy/actions/workflows/ci.yml/badge.svg)](https://github.com/zerocgo/taffy/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zerocgo/taffy.svg)](https://pkg.go.dev/github.com/zerocgo/taffy)

Zero-`cgo` Go bindings for [`taffy`](https://github.com/DioxusLabs/taffy) powered by [`scarf`](https://github.com/ekesti/scarf).

Computes CSS Flexbox, Grid, and Block UI layouts with `CGO_ENABLED=0` across 64-bit `linux`, `darwin`, and `windows` (`amd64` and `arm64`).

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
a, err := tree.NewLeaf(aStyle)
if err != nil {
	log.Fatal(err)
}

bStyle := taffy.DefaultStyle()
bStyle.FlexGrow = 2
bStyle.Height = taffy.Px(40)
b, err := tree.NewLeaf(bStyle)
if err != nil {
	log.Fatal(err)
}

rootStyle := taffy.DefaultStyle()
rootStyle.Width = taffy.Px(310)
rootStyle.GapWidth = taffy.LenPx(10)
root, err := tree.NewWithChildren(rootStyle, []taffy.NodeId{a, b})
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
if _, err := tree.LayoutsInto([]taffy.NodeId{a, b}, layouts[:]); err != nil {
	log.Fatal(err)
}
```

For CSS Grid containers, set `Display: taffy.DisplayGrid{}` and populate `GridTemplateColumns` with fractional track weights (`> 0` maps to `fr`, `<= 0` maps to `auto`).

### License

[MIT](LICENSE). Made by [Ray](https://github.com/so1ve) & [Ekesti Labs](https://github.com/ekesti) with ♥️
