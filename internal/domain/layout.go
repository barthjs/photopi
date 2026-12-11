package domain

// LayoutElementKind names what a LayoutElement draws.
type LayoutElementKind string

const (
	// LayoutElementSlot shows one capture of a run.
	LayoutElementSlot LayoutElementKind = "slot"
	// LayoutElementText shows a text with placeholders.
	LayoutElementText LayoutElementKind = "text"
	// LayoutElementImage shows a stored asset.
	LayoutElementImage LayoutElementKind = "image"
	// LayoutElementGroup holds other elements, which move and scale as one.
	LayoutElementGroup LayoutElementKind = "group"
)

// LayoutTextAlignX places the lines of a text horizontally in its box.
type LayoutTextAlignX string

const (
	LayoutTextAlignLeft   LayoutTextAlignX = "left"
	LayoutTextAlignCenter LayoutTextAlignX = "center"
	LayoutTextAlignRight  LayoutTextAlignX = "right"
)

// LayoutTextAlignY places the lines of a text vertically in its box.
type LayoutTextAlignY string

const (
	LayoutTextAlignTop    LayoutTextAlignY = "top"
	LayoutTextAlignMiddle LayoutTextAlignY = "middle"
	LayoutTextAlignBottom LayoutTextAlignY = "bottom"
)

// LayoutImageFit says how an image fills its box.
type LayoutImageFit string

const (
	// LayoutImageContain shows the whole image and leaves the rest of the box empty.
	LayoutImageContain LayoutImageFit = "contain"
	// LayoutImageCover fills the box and crops the image from its center.
	LayoutImageCover LayoutImageFit = "cover"
)

// LayoutElement is one entry of a page or the master. Its box is relative to the page size,
// and RotationDeg turns it clockwise around the center of the box.
// Exactly the field of its kind is set, and a group has no box of its own, since it spans its children.
// Locked only keeps the element in place in the editor and has no effect on printing.
type LayoutElement struct {
	ID          string            `json:"id"`
	Kind        LayoutElementKind `json:"kind"`
	Name        string            `json:"name,omitempty"`
	X           float64           `json:"x"`
	Y           float64           `json:"y"`
	W           float64           `json:"w"`
	H           float64           `json:"h"`
	RotationDeg float64           `json:"rotationDeg,omitzero"`
	Locked      bool              `json:"locked"`
	Slot        *LayoutSlot       `json:"slot,omitempty"`
	Text        *LayoutText       `json:"text,omitempty"`
	Image       *LayoutImage      `json:"image,omitempty"`
	Group       *LayoutGroup      `json:"group,omitempty"`
}

// LayoutSlot places one capture of a run. PhotoIndex numbers the captures from 1 over all pages,
// so the stacking order of the elements does not decide which photo a slot shows.
type LayoutSlot struct {
	PhotoIndex int `json:"photoIndex"`
}

// LayoutText draws a template whose placeholders are filled when printing.
// The text wraps at word boundaries within its box, and FitToBox shrinks the font until the text fits.
// The rules are described on the Layout rules page of the documentation.
type LayoutText struct {
	Template   string           `json:"template"`
	Font       string           `json:"font"`
	FontSizePt float64          `json:"fontSizePt"`
	FitToBox   bool             `json:"fitToBox"`
	Color      string           `json:"color"`
	AlignX     LayoutTextAlignX `json:"alignX"`
	AlignY     LayoutTextAlignY `json:"alignY"`
	// LineHeight is the distance of two baselines as a multiple of the font size.
	LineHeight float64          `json:"lineHeight"`
	Background LayoutBackground `json:"background"`
}

// LayoutBackground fills the box of a text, so it stays legible on any photo.
type LayoutBackground struct {
	Enabled bool    `json:"enabled"`
	Color   string  `json:"color"`
	Opacity float64 `json:"opacity"`
}

// LayoutImage draws a stored asset, named by its file name.
type LayoutImage struct {
	Asset   string         `json:"asset"`
	Fit     LayoutImageFit `json:"fit"`
	Opacity float64        `json:"opacity"`
}

// LayoutGroup holds elements in their stacking order.
type LayoutGroup struct {
	Children []LayoutElement `json:"children"`
}

// LayoutPage holds the elements of one printed sheet in stacking order, the last one on top.
type LayoutPage struct {
	Elements []LayoutElement `json:"elements"`
}

// LayoutMaster holds the elements drawn on every page, above the elements of the page.
type LayoutMaster struct {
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
// It carries JSON tags because the layout store persists it with their field names in every format.
type Layout struct {
	Name        string       `json:"name"`
	Description *string      `json:"description"`
	Paper       LayoutPaper  `json:"paper"`
	Pages       []LayoutPage `json:"pages"`
	Master      LayoutMaster `json:"master"`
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

// Fonts returns the fonts the texts of the layout use, each once, in the order they first appear.
func (l Layout) Fonts() []string {
	return l.collect(func(element LayoutElement) string {
		if element.Text == nil {
			return ""
		}
		return element.Text.Font
	})
}

// Assets returns the assets the images of the layout use, each once, in the order they first appear.
func (l Layout) Assets() []string {
	return l.collect(func(element LayoutElement) string {
		if element.Image == nil {
			return ""
		}
		return element.Image.Asset
	})
}

// collect returns the distinct, non-empty values pick returns for the elements of every page and the master.
func (l Layout) collect(pick func(LayoutElement) string) []string {
	seen := map[string]struct{}{}
	var values []string
	visit := func(element LayoutElement) {
		value := pick(element)
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		values = append(values, value)
	}

	for _, page := range l.Pages {
		WalkLayoutElements(page.Elements, visit)
	}
	WalkLayoutElements(l.Master.Elements, visit)

	return values
}
