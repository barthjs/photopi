package domain

// LayoutElementKind names what a LayoutElement draws.
type LayoutElementKind string

const (
	// LayoutElementSlot shows one capture of a run.
	LayoutElementSlot LayoutElementKind = "slot"
	// LayoutElementGroup holds other elements, which move and scale as one.
	LayoutElementGroup LayoutElementKind = "group"
)

// LayoutElement is one entry of a page. Its box is relative to the page size.
// Exactly the field of its kind is set, and a group has no box of its own, since it spans its children.
// Locked only keeps the element in place in the editor and has no effect on printing.
type LayoutElement struct {
	ID     string            `json:"id"`
	Kind   LayoutElementKind `json:"kind"`
	Name   string            `json:"name,omitempty"`
	X      float64           `json:"x"`
	Y      float64           `json:"y"`
	W      float64           `json:"w"`
	H      float64           `json:"h"`
	Locked bool              `json:"locked"`
	Slot   *LayoutSlot       `json:"slot,omitempty"`
	Group  *LayoutGroup      `json:"group,omitempty"`
}

// LayoutSlot places one capture of a run. PhotoIndex numbers the captures from 1 over all pages,
// so the stacking order of the elements does not decide which photo a slot shows.
type LayoutSlot struct {
	PhotoIndex int `json:"photoIndex"`
}

// LayoutGroup holds elements in their stacking order.
type LayoutGroup struct {
	Children []LayoutElement `json:"children"`
}

// LayoutPage holds the elements of one printed sheet in stacking order, the last one on top.
type LayoutPage struct {
	Elements []LayoutElement `json:"elements"`
}

// LayoutPaper is the physical page size a Layout is designed for.
type LayoutPaper struct {
	WidthMM  float64 `json:"widthMM"`
	HeightMM float64 `json:"heightMM"`
	// SafeMarginMM is a guide in the editor for the edge a printer may cut or leave white, printing ignores it.
	SafeMarginMM float64 `json:"safeMarginMM,omitzero"`
}

// Layout describes how the captures of a run are composed onto one or more pages.
// It carries JSON tags because the layout store persists it as JSON.
type Layout struct {
	Name        string       `json:"name"`
	Description *string      `json:"description"`
	Paper       LayoutPaper  `json:"paper"`
	Pages       []LayoutPage `json:"pages"`
}

// WalkLayoutElements calls fn for every element of elements and of their groups, parents before their children,
// in stacking order.
func WalkLayoutElements(elements []LayoutElement, fn func(LayoutElement)) {
	for _, element := range elements {
		fn(element)
		if element.Group != nil {
			WalkLayoutElements(element.Group.Children, fn)
		}
	}
}

// Slots returns the slots of the page in stacking order, including the ones in groups.
func (p LayoutPage) Slots() []LayoutElement {
	var slots []LayoutElement
	WalkLayoutElements(p.Elements, func(element LayoutElement) {
		if element.Slot != nil {
			slots = append(slots, element)
		}
	})
	return slots
}
