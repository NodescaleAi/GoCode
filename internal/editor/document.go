package editor

// Document stores the text and a simple in-memory undo/redo history.
type Document struct {
	text string
	undo []string
	redo []string
}

func NewDocument(initial string) *Document {
	return &Document{text: initial}
}

func (d *Document) Text() string {
	return d.text
}

func (d *Document) SetText(next string) {
	if next == d.text {
		return
	}
	d.undo = append(d.undo, d.text)
	d.text = next
	d.redo = nil
}

func (d *Document) Undo() bool {
	if len(d.undo) == 0 {
		return false
	}
	d.redo = append(d.redo, d.text)
	d.text = d.undo[len(d.undo)-1]
	d.undo = d.undo[:len(d.undo)-1]
	return true
}

func (d *Document) Redo() bool {
	if len(d.redo) == 0 {
		return false
	}
	d.undo = append(d.undo, d.text)
	d.text = d.redo[len(d.redo)-1]
	d.redo = d.redo[:len(d.redo)-1]
	return true
}
