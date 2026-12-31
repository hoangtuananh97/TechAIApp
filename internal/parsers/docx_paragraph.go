package parsers

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// edit replaces a stretch of an XML file.
type edit struct {
	start, end int
	text       string
}

// docxPart is one XML file inside a DOCX. Reading and writing walk through it in the same order, so blocks keep their numbers.
type docxPart struct {
	name   string
	kind   int // its place in docxTypes
	raw    []byte
	root   *node
	edits  []edit         // sorted, without overlap
	styles map[string]int // which ones are headings, and their level
}

// src returns a stretch of the file with the edits made so far.
func (p *docxPart) src(from, to int) string {
	i := sort.Search(len(p.edits), func(i int) bool { return p.edits[i].start >= from })
	if i == len(p.edits) || p.edits[i].start > to {
		return string(p.raw[from:to])
	}
	var b strings.Builder
	for ; i < len(p.edits) && p.edits[i].end <= to; i++ {
		b.Write(p.raw[from:p.edits[i].start])
		b.WriteString(p.edits[i].text)
		from = p.edits[i].end
	}
	b.Write(p.raw[from:to])
	return b.String()
}

func (p *docxPart) all(n *node) string { return p.src(n.start, n.end) }

// change adds an edit. It takes the place of the ones inside it, whose result is already in its text.
func (p *docxPart) change(e edit) {
	i := sort.Search(len(p.edits), func(i int) bool { return p.edits[i].start >= e.start })
	for i < len(p.edits) && p.edits[i].start == e.start && p.edits[i].end == e.start { // added in front of this place, not inside it
		i++
	}
	j := i
	for j < len(p.edits) && p.edits[j].start < e.end && p.edits[j].end <= e.end {
		j++
	}
	p.edits = slices.Replace(p.edits, i, j, e)
}

// each calls f for every paragraph, inner ones (in text boxes) before the one around them.
func (p *docxPart) each(n *node, cell bool, f func(n *node, cell bool) error) error {
	cell = cell || n.name == "w:tc"
	for _, k := range n.kids {
		if k.name == "w:del" || k.name == "w:moveFrom" { // removed text that is only kept as a record
			continue
		}
		if err := p.each(k, cell, f); err != nil {
			return err
		}
	}
	if n.name == "w:p" {
		return f(n, cell)
	}
	return nil
}

// docxPara is a paragraph with the things that have a place in it but no look: bookmarks, comments, removed text.
type docxPara struct {
	*para
	props       *node // w:pPr
	first, last string
	level       int  // of a heading
	bookmarks   bool // some are inside the text and will move
	deletions   bool
}

// paragraphReader collects the content of one paragraph.
type paragraphReader struct {
	*docxPart
	docxPara
	items []item
	wraps []wrap
	ends  int // items before the last thing that goes to the end; more items after it mean that it moves
	dels  int
}

func (p *docxPart) paragraph(n *node, cell bool) *docxPara {
	r := &paragraphReader{docxPart: p, ends: -1, dels: -1}
	r.children(n.kids, nil)
	r.bookmarks = r.bookmarks || r.ends >= 0 && r.ends < len(r.items)
	r.deletions = r.dels >= 0 && r.dels < len(r.items)
	r.fields()
	kind := Paragraph
	if r.props != nil {
		if r.level = headingLevel(r.props, r.styles); r.level > 0 {
			kind = Heading
		} else if r.props.kid("w:numPr") != nil {
			kind = ListItem
		}
	}
	if cell {
		kind = Cell
	}
	if r.para = newPara(kind, r.items, r.wraps); r.para == nil {
		return nil
	}
	return &r.docxPara
}

const mostLevels = 6 // of headings, as in Markdown

// headingLevel is 1 for a heading of the highest level and 0 for what is none. What it says itself goes before its style.
func headingLevel(props *node, styles map[string]int) int {
	if level, ok := outline(props); ok {
		return level
	}
	s := props.kid("w:pStyle")
	if s == nil {
		return 0
	}
	if level, ok := styles[s.attr["val"]]; ok {
		return level
	}
	if of, ok := strings.CutPrefix(strings.ToLower(s.attr["val"]), "heading"); ok { // the file does not say what its styles are
		n, _ := strconv.Atoi(strings.TrimSpace(of))
		return min(max(n, 1), mostLevels)
	}
	return 0
}

// outline is the level that a paragraph or a style says it has. Word counts from 0, and 9 is plain text.
func outline(props *node) (level int, ok bool) {
	o := props.kid("w:outlineLvl")
	if o == nil {
		return 0, false
	}
	n, err := strconv.Atoi(o.attr["val"])
	if err == nil && n >= 9 {
		return 0, true
	}
	return min(max(n+1, 1), mostLevels), true
}

var headingName = regexp.MustCompile(`(?i)^heading ([1-9])$`)

// headingStyles gives the level of each style. The ids of Word's own styles follow its language, their names are always English: "1" or "u1" is "heading 1".
func headingStyles(root *node) map[string]int {
	byID := map[string]*node{}
	for _, s := range root.kids {
		if s.name == "w:style" && s.attr["styleId"] != "" {
			byID[s.attr["styleId"]] = s
		}
	}
	levels := map[string]int{}
	for id, s := range byID {
		levels[id] = 0
		for range 20 { // a style takes over from the one it is based on; a broken file may go in circles
			if props := s.kid("w:pPr"); props != nil {
				if level, ok := outline(props); ok {
					levels[id] = level
					break
				}
			}
			if name := s.kid("w:name"); name != nil {
				if m := headingName.FindStringSubmatch(name.attr["val"]); m != nil {
					n, _ := strconv.Atoi(m[1])
					levels[id] = min(n, mostLevels)
					break
				}
			}
			on := s.kid("w:basedOn")
			if on == nil || byID[on.attr["val"]] == nil {
				break
			}
			s = byID[on.attr["val"]]
		}
	}
	return levels
}

func (r *paragraphReader) wrap(w wrap, stack []int) []int {
	r.wraps = append(r.wraps, w)
	return append(stack[:len(stack):len(stack)], len(r.wraps)-1)
}

func (r *paragraphReader) children(kids []*node, stack []int) {
	for _, k := range kids {
		switch k.name {
		case "w:pPr":
			r.props = k
		case "w:r":
			r.oneRun(k, stack)
		case "w:hyperlink", "w:ins", "w:moveTo", "w:smartTag", "w:customXml", "w:dir", "w:bdo", "w:sdt":
			inner, open, end := k, k.open, k.close
			if k.name == "w:sdt" {
				if inner = k.kid("w:sdtContent"); inner != nil {
					open, end = inner.open, inner.close
				}
			}
			if inner == nil || len(inner.kids) == 0 {
				r.last += r.all(k)
				continue
			}
			head := r.src(k.start, open)
			rest := inner.kids
			for len(rest) > 0 && strings.HasSuffix(rest[0].name, "Pr") {
				head += r.all(rest[0])
				rest = rest[1:]
			}
			r.children(rest, r.wrap(wrap{head, r.src(end, k.end), k.name != "w:hyperlink", k.name == "w:hyperlink"}, stack))
		case "w:proofErr":
		case "w:bookmarkStart", "w:commentRangeStart", "w:permStart", "w:moveFromRangeStart", "w:moveToRangeStart", "w:customXmlInsRangeStart", "w:customXmlDelRangeStart":
			r.first += r.all(k)
			r.bookmarks = r.bookmarks || len(r.items) > 0 && k.attr["name"] != "_GoBack" // Word's own note of the last cursor place
		case "w:bookmarkEnd", "w:commentRangeEnd", "w:permEnd", "w:moveFromRangeEnd", "w:moveToRangeEnd", "w:customXmlInsRangeEnd", "w:customXmlDelRangeEnd":
			r.last += r.all(k)
			if strings.HasPrefix(k.name, "w:comment") { // an end of a bookmark says too little to warn about
				r.ends = len(r.items)
			}
		case "w:del", "w:moveFrom":
			r.last += r.all(k)
			r.dels = len(r.items)
		default: // formulas, simple fields and whatever we do not know stay as they are
			r.items = append(r.items, item{atom: r.all(k), wraps: stack, once: k.name != "w:fldSimple" && k.name != "m:oMath"})
		}
	}
}

func (r *paragraphReader) oneRun(n *node, stack []int) {
	open := r.src(n.start, n.open)
	props, style := "", ""
	if len(n.kids) == 0 {
		return
	}
	end := r.src(n.close, n.end)
	for _, k := range n.kids {
		base := item{wraps: stack, style: style, run: open + props, end: end}
		if k.name == "w:rPr" {
			props = r.all(k)
			for _, x := range k.kids {
				switch x.name {
				// Word splits text for these although nobody can see a difference.
				case "w:lang", "w:noProof", "w:rPrChange", "w:kern", "w:szCs", "w:bCs", "w:iCs", "w:snapToGrid", "w:webHidden":
				default:
					style += r.all(x)
				}
			}
			continue
		}
		a := base
		a.atom, a.once = base.run+r.all(k)+end, true
		switch k.name {
		case "w:t":
			a = base
			if a.text = k.text; k.attr["space"] != "preserve" {
				a.text = strings.TrimSpace(a.text)
			}
		case "w:noBreakHyphen":
			a = base
			a.text = "\u2011"
		case "w:softHyphen", "w:lastRenderedPageBreak":
			continue
		case "w:commentReference":
			r.last += a.atom
			continue
		case "w:tab", "w:ptab":
			a.look, a.once = "\t", false
		case "w:cr":
			a.look, a.once = "\n", false
		case "w:br":
			if t := k.attr["type"]; t == "" || t == "textWrapping" {
				a.look, a.once = "\n", false
			}
		case "w:sym":
			a.once = false
		case "w:fldChar":
			a.field = map[string]byte{"begin": 'b', "separate": 's', "end": 'e'}[k.attr["fldCharType"]]
		case "w:instrText":
			a.field, a.instr = 'i', k.text
		}
		r.items = append(r.items, a)
	}
}

func (r *paragraphReader) render(items []item) string {
	return render(items, r.wraps, runText)
}

func runText(it item) string {
	// The prefix of the file is taken from its own closing tag: "</w:r>".
	prefix := strings.TrimSuffix(strings.TrimPrefix(strings.TrimRight(it.end, "> \t\r\n"), "</"), "r")
	return it.run + "<" + prefix + `t xml:space="preserve">` + escapeXML(it.text) + "</" + prefix + "t>" + it.end
}

// fields makes one atom of each field, for example a page number. The words of a link stay text, with the field around them like any other link.
func (r *paragraphReader) fields() {
	var out []item
	var begins []int
	for _, it := range r.items {
		out = append(out, it)
		if it.field == 'b' {
			begins = append(begins, len(out)-1)
		}
		if it.field != 'e' || len(begins) == 0 {
			continue
		}
		b := begins[len(begins)-1]
		begins = begins[:len(begins)-1]
		group := slices.Clone(out[b:])
		out = append(out[:b], r.field(group)...)
	}
	// A field that goes on in the next paragraph, such as a table of contents: its start stays in one piece.
	for i := len(begins) - 1; i >= 0; i-- {
		b := begins[i]
		n := slices.IndexFunc(out[b:], func(it item) bool { return it.field == 's' })
		end := len(out)
		if n >= 0 {
			end = b + n + 1
		}
		out = slices.Replace(out, b, end, r.atom(out[b:end], true))
	}
	r.items = out
}

// atom makes one item of several. What is around all of them stays around it, so that it is still shared with the text beside it.
func (r *paragraphReader) atom(group []item, once bool) item {
	stack := group[0].wraps
	for _, it := range group {
		n := 0
		for n < len(stack) && n < len(it.wraps) && stack[n] == it.wraps[n] {
			n++
		}
		stack = stack[:n]
	}
	return item{atom: r.bare(group, len(stack)), wraps: stack, once: once}
}

// bare renders items without the first n things around them.
func (r *paragraphReader) bare(items []item, n int) string {
	items = slices.Clone(items)
	for i := range items {
		items[i].wraps = items[i].wraps[n:]
	}
	return r.render(items)
}

func (r *paragraphReader) field(group []item) []item {
	sep, instr := -1, ""
	for i, it := range group {
		if it.field == 'i' {
			instr += it.instr
		}
		if it.field == 's' {
			sep = i
			break
		}
	}
	last := len(group) - 1
	stack := group[0].wraps
	same := sep > 0 && slices.Equal(stack, group[last].wraps)
	if words := strings.Fields(instr); !same || len(words) == 0 || !strings.EqualFold(words[0], "HYPERLINK") {
		return []item{r.atom(group, false)}
	}
	inner := group[sep+1 : last]
	text := false
	for _, it := range inner {
		if len(it.wraps) < len(stack) || !slices.Equal(it.wraps[:len(stack)], stack) || it.field != 0 {
			return []item{r.atom(group, false)}
		}
		text = text || it.atom == ""
	}
	if !text {
		return []item{r.atom(group, false)}
	}
	for _, it := range group[:sep+1] {
		if len(it.wraps) < len(stack) || !slices.Equal(it.wraps[:len(stack)], stack) {
			return []item{r.atom(group, false)}
		}
	}
	around := r.wrap(wrap{open: r.bare(group[:sep+1], len(stack)), close: r.bare(group[last:], len(stack)), link: true}, stack)
	for i := range inner {
		inner[i].wraps = slices.Concat(around, inner[i].wraps[len(stack):])
	}
	return inner
}
