package taffy

import (
	"errors"
	"math"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	scarf "github.com/ekesti/scarf/runtime"
)

func initTestLib(t testing.TB) {
	t.Helper()
	if p := os.Getenv("SCARF_TEST_LIB"); p != "" {
		SetDefaultOptions(scarf.WithPath(p))
		if err := Init(); err != nil {
			t.Fatalf("Init(%q): %v", p, err)
		}
		return
	}
	if err := Init(); err != nil {
		if os.Getenv("SCARF_REQUIRE_EMBEDDED") != "" {
			t.Fatalf("Init() with embedded library failed: %v", err)
		}
		t.Skipf("skipping FFI test (set SCARF_TEST_LIB or build with embedded library): %v", err)
	}
}

func TestFlexboxRowAndColumnCentering(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	childStyle := DefaultStyle()
	childStyle.Width = Px(60)
	childStyle.Height = Px(40)
	child, err := tree.NewLeaf(childStyle)
	if err != nil {
		t.Fatalf("NewLeaf: %v", err)
	}

	rootStyle := DefaultStyle()
	rootStyle.Width = Px(200)
	rootStyle.Height = Px(100)
	rootStyle.FlexDirection = FlexDirectionRow
	rootStyle.AlignItems = AlignItemsCenter
	rootStyle.JustifyContent = JustifyContentCenter
	rootStyle.Padding = UniformRect(LenPx(10))

	root, err := tree.NewWithChildren(rootStyle, []NodeId{child})
	if err != nil {
		t.Fatalf("NewWithChildren: %v", err)
	}

	if err := tree.ComputeLayout(root, AvailableSpaceDefinite{Value: 200}, AvailableSpaceDefinite{Value: 100}); err != nil {
		t.Fatalf("ComputeLayout row: %v", err)
	}

	rootLayout, err := tree.Layout(root)
	if err != nil {
		t.Fatalf("Layout(root): %v", err)
	}
	if rootLayout.Width != 200 || rootLayout.Height != 100 || rootLayout.ContentWidth != 180 || rootLayout.ContentHeight != 80 {
		t.Fatalf("rootLayout = %+v, want 200x100 content 180x80", rootLayout)
	}

	childLayout, err := tree.Layout(child)
	if err != nil {
		t.Fatalf("Layout(child): %v", err)
	}
	if childLayout.X != 70 || childLayout.Y != 30 || childLayout.Width != 60 || childLayout.Height != 40 {
		t.Fatalf("row childLayout = %+v, want (70,30,60,40)", childLayout)
	}

	// Switch to column direction with a second child and verify vertical centering + gap.
	child2Style := DefaultStyle()
	child2Style.Width = Px(80)
	child2Style.Height = Px(20)
	child2, err := tree.NewLeaf(child2Style)
	if err != nil {
		t.Fatalf("NewLeaf child2: %v", err)
	}
	if err := tree.AddChild(root, child2); err != nil {
		t.Fatalf("AddChild: %v", err)
	}

	rootStyle.FlexDirection = FlexDirectionColumn
	rootStyle.GapHeight = LenPx(10)
	if err := tree.SetStyle(root, rootStyle); err != nil {
		t.Fatalf("SetStyle: %v", err)
	}

	if err := tree.ComputeLayout(root, AvailableSpaceDefinite{Value: 200}, AvailableSpaceDefinite{Value: 100}); err != nil {
		t.Fatalf("ComputeLayout column: %v", err)
	}

	// Content box is 180x80 at (10,10); children total height = 40 + 10 + 20 = 70 -> y starts at 10 + (80-70)/2 = 15.
	l1, err := tree.Layout(child)
	if err != nil {
		t.Fatalf("Layout(child): %v", err)
	}
	l2, err := tree.Layout(child2)
	if err != nil {
		t.Fatalf("Layout(child2): %v", err)
	}
	if l1.X != 70 || l1.Y != 15 {
		t.Fatalf("col l1 = (%v,%v), want (70,15)", l1.X, l1.Y)
	}
	if l2.X != 60 || l2.Y != 65 {
		t.Fatalf("col l2 = (%v,%v), want (60,65)", l2.X, l2.Y)
	}
}

func TestFlexGrowPaddingGapAndLayoutsInto(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	aStyle := DefaultStyle()
	aStyle.FlexGrow = 1
	aStyle.Height = Px(50)
	a, err := tree.NewLeaf(aStyle)
	if err != nil {
		t.Fatalf("NewLeaf a: %v", err)
	}

	bStyle := DefaultStyle()
	bStyle.FlexGrow = 2
	bStyle.Height = Px(50)
	b, err := tree.NewLeaf(bStyle)
	if err != nil {
		t.Fatalf("NewLeaf b: %v", err)
	}

	rootStyle := DefaultStyle()
	rootStyle.Width = Px(330)
	rootStyle.Height = Px(70)
	rootStyle.Padding = UniformRect(LenPx(10))
	rootStyle.GapWidth = LenPx(10)
	root, err := tree.NewWithChildren(rootStyle, []NodeId{a, b})
	if err != nil {
		t.Fatalf("NewWithChildren: %v", err)
	}

	if err := tree.ComputeLayout(root, AvailableSpaceDefinite{Value: 330}, AvailableSpaceDefinite{Value: 70}); err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}

	// Inner width = 330 - 20 = 310; minus 10px gap = 300 split 1:2 -> 100 and 200.
	nodes := []NodeId{root, a, b}
	layouts := make([]Layout, len(nodes))
	n, err := tree.LayoutsInto(nodes, layouts)
	if err != nil {
		t.Fatalf("LayoutsInto: %v", err)
	}
	if n != 3 {
		t.Fatalf("LayoutsInto wrote %d, want 3", n)
	}
	if layouts[0].ContentWidth != 310 || layouts[0].ContentHeight != 50 {
		t.Fatalf("root layout = %+v, want content 310x50", layouts[0])
	}
	if layouts[1].X != 10 || layouts[1].Y != 10 || layouts[1].Width != 100 || layouts[1].Height != 50 {
		t.Fatalf("a layout = %+v, want (10,10,100,50)", layouts[1])
	}
	if layouts[2].X != 120 || layouts[2].Y != 10 || layouts[2].Width != 200 || layouts[2].Height != 50 {
		t.Fatalf("b layout = %+v, want (120,10,200,50)", layouts[2])
	}

	// Shorter output slice caps written count without error.
	short := make([]Layout, 2)
	n, err = tree.LayoutsInto(nodes, short)
	if err != nil {
		t.Fatalf("LayoutsInto short: %v", err)
	}
	if n != 2 || short[1] != layouts[1] {
		t.Fatalf("short LayoutsInto = (%d, %+v), want (2, %+v)", n, short[1], layouts[1])
	}
}

func TestCSSGridTemplateRowsColumnsAndSpan(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	headerStyle := DefaultStyle()
	headerStyle.GridColumnStart = 1
	headerStyle.GridColumnSpan = 2
	headerStyle.GridRowStart = 1
	headerStyle.GridRowSpan = 1
	header, err := tree.NewLeaf(headerStyle)
	if err != nil {
		t.Fatalf("NewLeaf header: %v", err)
	}

	c1, err := tree.NewLeaf(DefaultStyle())
	if err != nil {
		t.Fatalf("NewLeaf c1: %v", err)
	}
	c2, err := tree.NewLeaf(DefaultStyle())
	if err != nil {
		t.Fatalf("NewLeaf c2: %v", err)
	}

	gridStyle := DefaultStyle()
	gridStyle.Display = DisplayGrid
	gridStyle.Width = Px(310)
	gridStyle.Height = Px(160)
	gridStyle.GapWidth = LenPx(10)
	gridStyle.GapHeight = LenPx(10)
	gridStyle.GridTemplateColumns = []float32{1, 2}
	gridStyle.GridTemplateRows = []float32{1, 2}
	gridStyle.GridAutoFlow = GridAutoFlowRow
	grid, err := tree.NewLeaf(gridStyle)
	if err != nil {
		t.Fatalf("NewLeaf grid: %v", err)
	}

	if err := tree.SetChildren(grid, []NodeId{header, c1, c2}); err != nil {
		t.Fatalf("SetChildren: %v", err)
	}
	if err := tree.ComputeLayout(grid, AvailableSpaceDefinite{Value: 310}, AvailableSpaceDefinite{Value: 160}); err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}

	var out [3]Layout
	if _, err := tree.LayoutsInto([]NodeId{header, c1, c2}, out[:]); err != nil {
		t.Fatalf("LayoutsInto: %v", err)
	}
	// Columns: 300px split 1:2 -> 100px, 200px (gap 10).
	// Rows: 150px split 1:2 -> 50px, 100px (gap 10).
	if out[0].X != 0 || out[0].Y != 0 || out[0].Width != 310 || out[0].Height != 50 {
		t.Fatalf("header layout = %+v, want (0,0,310,50)", out[0])
	}
	if out[1].X != 0 || out[1].Y != 60 || out[1].Width != 100 || out[1].Height != 100 {
		t.Fatalf("c1 layout = %+v, want (0,60,100,100)", out[1])
	}
	if out[2].X != 110 || out[2].Y != 60 || out[2].Width != 200 || out[2].Height != 100 {
		t.Fatalf("c2 layout = %+v, want (110,60,200,100)", out[2])
	}
}

func TestAbsoluteInsetAspectRatioBoxSizingAndAlignSelf(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	badgeStyle := DefaultStyle()
	badgeStyle.Position = PositionAbsolute
	badgeStyle.Inset = InsetRect{
		Left:   Px(15),
		Top:    Px(10),
		Right:  Auto(),
		Bottom: Auto(),
	}
	badgeStyle.Width = Px(80)
	badgeStyle.AspectRatio = AspectRatio(2.0) // height = 40
	badge, err := tree.NewLeaf(badgeStyle)
	if err != nil {
		t.Fatalf("NewLeaf badge: %v", err)
	}

	boxStyle := DefaultStyle()
	boxStyle.BoxSizing = BoxSizingContentBox
	boxStyle.Width = Px(50)
	boxStyle.Height = Px(30)
	boxStyle.Padding = UniformRect(LenPx(5)) // border box becomes 60x40
	boxStyle.AlignSelf = AlignItemsFlexEnd
	boxStyle.OverflowX = OverflowScroll
	boxStyle.OverflowY = OverflowHidden
	boxStyle.ScrollbarWidth = 10
	box, err := tree.NewLeaf(boxStyle)
	if err != nil {
		t.Fatalf("NewLeaf box: %v", err)
	}

	rootStyle := DefaultStyle()
	rootStyle.Width = Px(200)
	rootStyle.Height = Px(100)
	rootStyle.AlignItems = AlignItemsFlexStart
	rootStyle.AlignContent = JustifyContentFlexStart
	root, err := tree.NewWithChildren(rootStyle, []NodeId{badge, box})
	if err != nil {
		t.Fatalf("NewWithChildren: %v", err)
	}

	if err := tree.ComputeLayout(root, AvailableSpaceDefinite{Value: 200}, AvailableSpaceDefinite{Value: 100}); err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}

	badgeLayout, err := tree.Layout(badge)
	if err != nil {
		t.Fatalf("Layout(badge): %v", err)
	}
	if badgeLayout.X != 15 || badgeLayout.Y != 10 || badgeLayout.Width != 80 || badgeLayout.Height != 40 {
		t.Fatalf("badge layout = %+v, want (15,10,80,40)", badgeLayout)
	}

	boxLayout, err := tree.Layout(box)
	if err != nil {
		t.Fatalf("Layout(box): %v", err)
	}
	// ContentBox 50x30 + 5px padding on each side = 60x40; FlexEnd in 100px tall container -> y = 60.
	if boxLayout.Width != 60 || boxLayout.Height != 40 || boxLayout.Y != 60 {
		t.Fatalf("box layout = %+v, want width=60 height=40 y=60", boxLayout)
	}
}

func TestComputeLayoutWithMeasureTextWrapping(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	// Real Go word-wrapping measurer: monospace 10px wide, 20px line height.
	const (
		charW = float32(10)
		lineH = float32(20)
	)
	texts := map[uint64]string{
		1: "hello world from taffy",
		2: "short",
	}

	var callbackCalls atomic.Int32
	measurer := MeasureFuncFn(func(
		nodeID uint64,
		knownWidth, knownHeight *float32,
		availableWidth, _ AvailableSpace,
	) Size {
		callbackCalls.Add(1)
		text, ok := texts[nodeID]
		if !ok {
			t.Errorf("unexpected measure callback for nodeID %d", nodeID)
			return Size{}
		}

		words := strings.Fields(text)
		var maxWidth float32
		switch {
		case knownWidth != nil:
			maxWidth = *knownWidth
		default:
			switch aw := availableWidth.(type) {
			case AvailableSpaceDefinite:
				maxWidth = aw.Value
			case AvailableSpaceMinContent:
				maxWidth = 0
			case AvailableSpaceMaxContent:
				maxWidth = math.MaxFloat32
			}
		}

		lines := 1
		var lineW, widest float32
		for _, w := range words {
			wordW := float32(len(w)) * charW
			if lineW == 0 {
				lineW = wordW
			} else if lineW+charW+wordW <= maxWidth {
				lineW += charW + wordW
			} else {
				if lineW > widest {
					widest = lineW
				}
				lines++
				lineW = wordW
			}
		}
		if lineW > widest {
			widest = lineW
		}

		outW := widest
		if knownWidth != nil {
			outW = *knownWidth
		}
		outH := float32(lines) * lineH
		if knownHeight != nil {
			outH = *knownHeight
		}
		return Size{Width: outW, Height: outH}
	})

	// Unmeasured spacer leaf (no context -> must never invoke callback).
	spacerStyle := DefaultStyle()
	spacerStyle.Width = Px(100)
	spacerStyle.Height = Px(10)
	spacer, err := tree.NewLeaf(spacerStyle)
	if err != nil {
		t.Fatalf("NewLeaf spacer: %v", err)
	}

	paragraph, err := tree.NewLeafWithContext(DefaultStyle(), 1)
	if err != nil {
		t.Fatalf("NewLeafWithContext paragraph: %v", err)
	}
	caption, err := tree.NewLeafWithContext(DefaultStyle(), 2)
	if err != nil {
		t.Fatalf("NewLeafWithContext caption: %v", err)
	}

	rootStyle := DefaultStyle()
	rootStyle.FlexDirection = FlexDirectionColumn
	rootStyle.Width = Px(120)
	root, err := tree.NewWithChildren(rootStyle, []NodeId{spacer, paragraph, caption})
	if err != nil {
		t.Fatalf("NewWithChildren: %v", err)
	}

	// At 120px width (12 chars/line):
	// "hello world" (11 chars = 110px) -> line 1
	// "from taffy"  (10 chars = 100px) -> line 2
	// Total paragraph height = 40px.
	if err := tree.ComputeLayoutWithMeasure(
		root,
		AvailableSpaceDefinite{Value: 120},
		AvailableSpaceMaxContent{},
		measurer,
	); err != nil {
		t.Fatalf("ComputeLayoutWithMeasure (120px): %v", err)
	}
	if callbackCalls.Load() == 0 {
		t.Fatal("expected measure callback to be invoked at least once")
	}

	pl, err := tree.Layout(paragraph)
	if err != nil {
		t.Fatalf("Layout(paragraph): %v", err)
	}
	cl, err := tree.Layout(caption)
	if err != nil {
		t.Fatalf("Layout(caption): %v", err)
	}
	if pl.Y != 10 || pl.Width != 120 || pl.Height != 40 {
		t.Fatalf("120px paragraph layout = %+v, want y=10 w=120 h=40", pl)
	}
	if cl.Y != 50 || cl.Height != 20 {
		t.Fatalf("120px caption layout = %+v, want y=50 h=20", cl)
	}

	// Narrow container to 60px (6 chars/line):
	// "hello" (5), "world" (5), "from" (4), "taffy" (5) -> 4 lines = 80px.
	rootStyle.Width = Px(60)
	if err := tree.SetStyle(root, rootStyle); err != nil {
		t.Fatalf("SetStyle narrow: %v", err)
	}
	if err := tree.ComputeLayoutWithMeasure(
		root,
		AvailableSpaceDefinite{Value: 60},
		AvailableSpaceMaxContent{},
		measurer,
	); err != nil {
		t.Fatalf("ComputeLayoutWithMeasure (60px): %v", err)
	}

	pl, err = tree.Layout(paragraph)
	if err != nil {
		t.Fatalf("Layout(paragraph narrow): %v", err)
	}
	if pl.Height != 80 {
		t.Fatalf("60px paragraph height = %v, want 80", pl.Height)
	}

	// Reassign paragraph's context tag to 2 ("short" -> 1 line = 20px).
	tag2 := uint64(2)
	if err := tree.SetNodeContext(paragraph, &tag2); err != nil {
		t.Fatalf("SetNodeContext: %v", err)
	}
	if err := tree.ComputeLayoutWithMeasure(
		root,
		AvailableSpaceDefinite{Value: 60},
		AvailableSpaceMaxContent{},
		measurer,
	); err != nil {
		t.Fatalf("ComputeLayoutWithMeasure (updated tag): %v", err)
	}

	pl, err = tree.Layout(paragraph)
	if err != nil {
		t.Fatalf("Layout(paragraph updated): %v", err)
	}
	if pl.Height != 20 {
		t.Fatalf("updated paragraph height = %v, want 20", pl.Height)
	}
}

func TestBatchNewLeavesAndSetStyles(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	initial := make([]Style, 4)
	for i := range initial {
		s := DefaultStyle()
		s.Width = Px(10)
		s.Height = Px(20)
		initial[i] = s
	}

	leaves, err := tree.NewLeaves(initial)
	if err != nil {
		t.Fatalf("NewLeaves: %v", err)
	}
	if len(leaves) != 4 {
		t.Fatalf("len(leaves) = %d, want 4", len(leaves))
	}

	rootStyle := DefaultStyle()
	rootStyle.FlexDirection = FlexDirectionRow
	root, err := tree.NewWithChildren(rootStyle, leaves)
	if err != nil {
		t.Fatalf("NewWithChildren: %v", err)
	}

	updates := make([]NodeStyleUpdate, len(leaves))
	for i, id := range leaves {
		s := DefaultStyle()
		s.Width = Px(float32((i + 1) * 25))
		s.Height = Px(30)
		updates[i] = NodeStyleUpdate{Node: id, Style: s}
	}
	if err := tree.SetStyles(updates); err != nil {
		t.Fatalf("SetStyles: %v", err)
	}

	if err := tree.ComputeLayout(root, AvailableSpaceMaxContent{}, AvailableSpaceMaxContent{}); err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}

	out := make([]Layout, len(leaves))
	n, err := tree.LayoutsInto(leaves, out)
	if err != nil {
		t.Fatalf("LayoutsInto: %v", err)
	}
	if n != 4 {
		t.Fatalf("LayoutsInto wrote %d, want 4", n)
	}

	var wantX float32
	for i, l := range out {
		wantW := float32((i + 1) * 25)
		if l.X != wantX || l.Width != wantW || l.Height != 30 {
			t.Fatalf("leaf[%d] = %+v, want x=%v w=%v h=30", i, l, wantX, wantW)
		}
		wantX += wantW
	}

	// Batch SetStyles with an invalid node fails atomically without mutating earlier entries.
	bogus := NodeId{Raw: 0xbadc0de}
	err = tree.SetStyles([]NodeStyleUpdate{
		{Node: leaves[0], Style: DefaultStyle()},
		{Node: bogus, Style: DefaultStyle()},
	})
	var invalidErr TaffyErrorInvalidNode
	if !errors.As(err, &invalidErr) || invalidErr.Value != bogus.Raw {
		t.Fatalf("SetStyles(bogus) err = %T (%v), want TaffyErrorInvalidNode(%d)", err, err, bogus.Raw)
	}
}

func TestInvalidNodeTypedErrors(t *testing.T) {
	initTestLib(t)

	tree := NewTree()
	defer tree.Close()

	bogus := NodeId{Raw: 0xdeadbeef}
	_, err := tree.Layout(bogus)
	var invalidErr TaffyErrorInvalidNode
	if !errors.As(err, &invalidErr) || invalidErr.Value != bogus.Raw {
		t.Fatalf("Layout(bogus) err = %T (%v), want TaffyErrorInvalidNode(%d)", err, err, bogus.Raw)
	}

	node, err := tree.NewLeaf(DefaultStyle())
	if err != nil {
		t.Fatalf("NewLeaf: %v", err)
	}
	if err := tree.Remove(node); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	_, err = tree.Layout(node)
	invalidErr = TaffyErrorInvalidNode{}
	if !errors.As(err, &invalidErr) || invalidErr.Value != node.Raw {
		t.Fatalf("Layout(removed) err = %T (%v), want TaffyErrorInvalidNode(%d)", err, err, node.Raw)
	}

	n2, err := tree.NewLeaf(DefaultStyle())
	if err != nil {
		t.Fatalf("NewLeaf n2: %v", err)
	}
	tree.Clear()

	err = tree.ComputeLayout(n2, AvailableSpaceMaxContent{}, AvailableSpaceMaxContent{})
	invalidErr = TaffyErrorInvalidNode{}
	if !errors.As(err, &invalidErr) || invalidErr.Value != n2.Raw {
		t.Fatalf("ComputeLayout(cleared) err = %T (%v), want TaffyErrorInvalidNode(%d)", err, err, n2.Raw)
	}
}
