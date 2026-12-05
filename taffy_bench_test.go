package taffy

import "testing"

func buildFlexBenchTree(b *testing.B, groups, perGroup int) (*Tree, NodeId, []NodeId) {
	b.Helper()
	tree := NewTree()

	leafStyle := DefaultStyle()
	leafStyle.FlexGrow = 1
	leafStyle.Height = Px(28)
	leafStyle.Margin = UniformRect(LenPx(2))

	rowStyle := DefaultStyle()
	rowStyle.FlexDirection = FlexDirectionRow
	rowStyle.GapWidth = LenPx(6)
	rowStyle.Padding = UniformRect(LenPx(4))

	allNodes := make([]NodeId, 0, groups*(perGroup+1)+1)
	rows := make([]NodeId, 0, groups)
	for range groups {
		styles := make([]Style, perGroup)
		for i := range styles {
			styles[i] = leafStyle
		}
		leaves, err := tree.NewLeaves(styles)
		if err != nil {
			b.Fatalf("NewLeaves: %v", err)
		}
		allNodes = append(allNodes, leaves...)
		row, err := tree.NewWithChildren(rowStyle, leaves)
		if err != nil {
			b.Fatalf("NewWithChildren row: %v", err)
		}
		rows = append(rows, row)
		allNodes = append(allNodes, row)
	}

	rootStyle := DefaultStyle()
	rootStyle.FlexDirection = FlexDirectionColumn
	rootStyle.Width = Px(1280)
	rootStyle.Padding = UniformRect(LenPx(12))
	rootStyle.GapHeight = LenPx(8)
	root, err := tree.NewWithChildren(rootStyle, rows)
	if err != nil {
		b.Fatalf("NewWithChildren root: %v", err)
	}
	allNodes = append(allNodes, root)
	return tree, root, allNodes
}

func BenchmarkComputeLayout100Nodes(b *testing.B) {
	initTestLib(b)
	tree, root, nodes := buildFlexBenchTree(b, 10, 9)
	defer tree.Close()

	out := make([]Layout, len(nodes))
	availW := AvailableSpaceDefinite{Value: 1280}
	availH := AvailableSpaceMaxContent{}

	b.ResetTimer()
	for b.Loop() {
		if err := tree.ComputeLayout(root, availW, availH); err != nil {
			b.Fatalf("ComputeLayout: %v", err)
		}
		if _, err := tree.LayoutsInto(nodes, out); err != nil {
			b.Fatalf("LayoutsInto: %v", err)
		}
	}
}

func BenchmarkComputeLayout500Nodes(b *testing.B) {
	initTestLib(b)
	tree, root, nodes := buildFlexBenchTree(b, 50, 9)
	defer tree.Close()

	out := make([]Layout, len(nodes))
	availW := AvailableSpaceDefinite{Value: 1280}
	availH := AvailableSpaceMaxContent{}

	b.ResetTimer()
	for b.Loop() {
		if err := tree.ComputeLayout(root, availW, availH); err != nil {
			b.Fatalf("ComputeLayout: %v", err)
		}
		if _, err := tree.LayoutsInto(nodes, out); err != nil {
			b.Fatalf("LayoutsInto: %v", err)
		}
	}
}

func BenchmarkLayoutsInto100Nodes(b *testing.B) {
	initTestLib(b)
	tree, root, nodes := buildFlexBenchTree(b, 10, 9)
	defer tree.Close()

	if err := tree.ComputeLayout(root, AvailableSpaceDefinite{Value: 1280}, AvailableSpaceMaxContent{}); err != nil {
		b.Fatalf("ComputeLayout: %v", err)
	}
	out := make([]Layout, len(nodes))
	b.ResetTimer()
	for b.Loop() {
		if _, err := tree.LayoutsInto(nodes, out); err != nil {
			b.Fatalf("LayoutsInto: %v", err)
		}
	}
}
