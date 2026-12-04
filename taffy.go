package taffy

// DefaultStyle returns a Style initialized with CSS/Taffy defaults so callers
// can override only the properties they need.
func DefaultStyle() Style {
	zero := LenPx(0)
	zeroRect := UniformRect(zero)
	return Style{
		Display:        DisplayFlex{},
		Position:       PositionRelative{},
		FlexDirection:  FlexDirectionRow{},
		FlexWrap:       FlexWrapNoWrap{},
		AlignItems:     AlignItemsNormal{},
		JustifyContent: JustifyContentNormal{},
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
