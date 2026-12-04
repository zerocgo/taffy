package taffy

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	scarf "github.com/ekesti/scarf/runtime"
)

func testLibPath(t testing.TB) string {
	t.Helper()
	if p := os.Getenv("SCARF_TEST_LIB"); p != "" {
		return p
	}
	return filepath.Join("target", "release", scarf.PlatformLibFilename(DefaultLibName))
}

func initDefaultForTest(t testing.TB) {
	t.Helper()
	SetDefaultOptions(scarf.WithPath(testLibPath(t)))
	if err := Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
}

func TestFlexboxRowAndColumnCentering(t *testing.T) {
	initDefaultForTest(t)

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
	rootStyle.FlexDirection = FlexDirectionRow{}
	rootStyle.AlignItems = AlignItemsCenter{}
	rootStyle.JustifyContent = JustifyContentCenter{}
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

	rootStyle.FlexDirection = FlexDirectionColumn{}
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
	initDefaultForTest(t)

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

func TestCSSGridAndSetChildren(t *testing.T) {
	initDefaultForTest(t)

	tree := NewTree()
	defer tree.Close()

	itemStyle := DefaultStyle()
	itemStyle.Height = Px(30)
	c1, err := tree.NewLeaf(itemStyle)
	if err != nil {
		t.Fatalf("NewLeaf c1: %v", err)
	}
	c2, err := tree.NewLeaf(itemStyle)
	if err != nil {
		t.Fatalf("NewLeaf c2: %v", err)
	}

	gridStyle := DefaultStyle()
	gridStyle.Display = DisplayGrid{}
	gridStyle.Width = Px(310)
	gridStyle.GapWidth = LenPx(10)
	gridStyle.GridTemplateColumns = []float32{1, 2}
	grid, err := tree.NewLeaf(gridStyle)
	if err != nil {
		t.Fatalf("NewLeaf grid: %v", err)
	}

	if err := tree.SetChildren(grid, []NodeId{c1, c2}); err != nil {
		t.Fatalf("SetChildren: %v", err)
	}
	if err := tree.ComputeLayout(grid, AvailableSpaceDefinite{Value: 310}, AvailableSpaceMaxContent{}); err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}

	var out [2]Layout
	if _, err := tree.LayoutsInto([]NodeId{c1, c2}, out[:]); err != nil {
		t.Fatalf("LayoutsInto: %v", err)
	}
	if out[0].X != 0 || out[0].Width != 100 || out[1].X != 110 || out[1].Width != 200 {
		t.Fatalf("grid layouts = %+v, want [x=0 w=100, x=110 w=200]", out)
	}
}

func TestInvalidNodeTypedErrors(t *testing.T) {
	initDefaultForTest(t)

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
