package chartcore

// ComputeSegmentedCategory exposes computeSegmentedCategoryWithScratch to external package tests.
func ComputeSegmentedCategory(
	g *AreaGeometry,
	series []TrendSeries,
	isHidden func(string) bool,
	catIdx int,
	mode BarMode,
	value Linear,
	extentPx float32,
) SegmentedCategorySpans {
	var scratch SegmentedScratch
	return computeSegmentedCategoryWithScratch(&scratch, g, series, isHidden, catIdx, mode, value, extentPx)
}

// DistributeSegmentedLengths exposes distributeSegmentedLengthsWithScratch to external package tests.
func DistributeSegmentedLengths(dst []float32, parts []SegmentedPart, fillPx, minSeg float32) []float32 {
	scratch := SegmentedScratch{lengths: dst}
	return distributeSegmentedLengthsWithScratch(&scratch, parts, fillPx, minSeg)
}
