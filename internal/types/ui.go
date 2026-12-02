package types

type LayoutType string

const (
	SPEAKER LayoutType = "speaker"
	GRID    LayoutType = "grid"
)

var layoutOrder = []LayoutType{
	GRID,
	SPEAKER,
}

func (l LayoutType) NextLayout() LayoutType {
	for i, layout := range layoutOrder {
		if layout == l {
			return layoutOrder[(i+1)%len(layoutOrder)]
		}
	}

	return layoutOrder[0]
}
