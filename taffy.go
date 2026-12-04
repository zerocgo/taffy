package taffy

// MeasureFuncFn adapts a plain Go function to MeasureFunc.
type MeasureFuncFn func(nodeID uint64, knownWidth, knownHeight *float32, availableWidth, availableHeight AvailableSpace) Size

// Measure implements MeasureFunc.
func (f MeasureFuncFn) Measure(nodeID uint64, knownWidth, knownHeight *float32, availableWidth, availableHeight AvailableSpace) Size {
	return f(nodeID, knownWidth, knownHeight, availableWidth, availableHeight)
}

// DefaultStyle returns a Style initialized with CSS/Taffy defaults so callers
// can override only the properties they need.
func DefaultStyle() Style {
	zero := LenPx(0)
	zeroRect := UniformRect(zero)
	return Style{
		Display:        DisplayFlex,
		BoxSizing:      BoxSizingBorderBox,
		OverflowX:      OverflowVisible,
		OverflowY:      OverflowVisible,
		ScrollbarWidth: 0,
		Position:       PositionRelative,
		Inset:          AutoInsetRect(),
		FlexDirection:  FlexDirectionRow,
		FlexWrap:       FlexWrapNoWrap,
		AlignItems:     AlignItemsNormal,
		AlignSelf:      AlignItemsNormal,
		AlignContent:   JustifyContentNormal,
		JustifyContent: JustifyContentNormal,
		FlexGrow:       0,
		FlexShrink:     1,
		FlexBasis:      Auto(),
		Width:          Auto(),
		Height:         Auto(),
		MinWidth:       Auto(),
		MinHeight:      Auto(),
		MaxWidth:       Auto(),
		MaxHeight:      Auto(),
		GapWidth:       zero,
		GapHeight:      zero,
		Padding:        zeroRect,
		Margin:         zeroRect,
		Border:         zeroRect,
		GridAutoFlow:   GridAutoFlowRow,
	}
}

// Px returns a fixed-length Dimension in pixels/points.
func Px(v float32) Dimension {
	return DimensionLength{Value: v}
}

// Pct returns a percentage Dimension in the [0, 1] range.
func Pct(v float32) Dimension {
	return DimensionPercent{Value: v}
}

// Auto returns an automatically sized Dimension.
func Auto() Dimension {
	return DimensionAuto{}
}

// LenPx returns a fixed-length LengthPercentage in pixels/points.
func LenPx(v float32) LengthPercentage {
	return LengthPercentageLength{Value: v}
}

// LenPct returns a percentage LengthPercentage in the [0, 1] range.
func LenPct(v float32) LengthPercentage {
	return LengthPercentagePercent{Value: v}
}

// UniformRect returns a Rect with all four edges set to v.
func UniformRect(v LengthPercentage) Rect {
	return Rect{
		Left:   v,
		Right:  v,
		Top:    v,
		Bottom: v,
	}
}

// AutoInsetRect returns an InsetRect with all four edges set to Auto.
func AutoInsetRect() InsetRect {
	return UniformInsetRect(Auto())
}

// UniformInsetRect returns an InsetRect with all four edges set to v.
func UniformInsetRect(v Dimension) InsetRect {
	return InsetRect{
		Left:   v,
		Right:  v,
		Top:    v,
		Bottom: v,
	}
}

// AspectRatio returns a pointer to ratio for Style.AspectRatio.
func AspectRatio(ratio float32) *float32 {
	return &ratio
}
