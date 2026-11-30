package runtime

// FLAG vectors are a Clojure-style 32-way trie plus a tail of at most 32
// values. Persistent conj/assoc/pop copy O(log32 n) nodes. Transients stamp a
// session on copied nodes and update them in place until persistent!.

const (
	vecBits  = 5
	vecWidth = 32
	vecMask  = vecWidth - 1
)

type vecEdit struct {
	alive bool
}

type vecNode struct {
	edit     *vecEdit
	children []*vecNode // length 32 on branches
	values   []Value    // length 32 on tree leaves
}

type vecTree struct {
	cnt   int
	shift uint
	root  *vecNode
	tail  []Value
}

func newBranch(edit *vecEdit) *vecNode {
	return &vecNode{edit: edit, children: make([]*vecNode, vecWidth)}
}

func newLeafNode(edit *vecEdit, src []Value) *vecNode {
	vs := make([]Value, vecWidth)
	copy(vs, src)
	return &vecNode{edit: edit, values: vs}
}

func (n *vecNode) clone(edit *vecEdit) *vecNode {
	out := &vecNode{edit: edit}
	if n.children != nil {
		out.children = make([]*vecNode, vecWidth)
		copy(out.children, n.children)
	}
	if n.values != nil {
		out.values = make([]Value, vecWidth)
		copy(out.values, n.values)
	}
	return out
}

func (n *vecNode) editable(e *vecEdit) *vecNode {
	if e != nil && e.alive && n.edit == e {
		return n
	}
	return n.clone(e)
}

func newPath(edit *vecEdit, level uint, node *vecNode) *vecNode {
	if level == 0 {
		return node
	}
	ret := newBranch(edit)
	ret.children[0] = newPath(edit, level-vecBits, node)
	return ret
}

func vecTailoff(cnt int) int {
	if cnt < vecWidth {
		return 0
	}
	return ((cnt - 1) >> vecBits) << vecBits
}

func (t *vecTree) tailoff() int { return vecTailoff(t.cnt) }

func arrayFor(cnt int, shift uint, root *vecNode, tail []Value, i int) []Value {
	if i >= vecTailoff(cnt) {
		return tail
	}
	n := root
	for level := shift; level > 0; level -= vecBits {
		n = n.children[(i>>level)&vecMask]
	}
	return n.values
}

func (t *vecTree) arrayFor(i int) []Value {
	return arrayFor(t.cnt, t.shift, t.root, t.tail, i)
}

func (t *vecTree) get(i int) Value {
	return t.arrayFor(i)[i&vecMask]
}

func rootOverflow(cnt int, shift uint) bool {
	return uint(cnt>>vecBits) > uint(1)<<shift
}

func pushTail(edit *vecEdit, cnt int, level uint, parent, tailnode *vecNode) *vecNode {
	subidx := ((cnt - 1) >> level) & vecMask
	ret := parent.editable(edit)
	if level == vecBits {
		ret.children[subidx] = tailnode
		return ret
	}
	child := ret.children[subidx]
	var nodeToInsert *vecNode
	if child != nil {
		nodeToInsert = pushTail(edit, cnt, level-vecBits, child, tailnode)
	} else {
		nodeToInsert = newPath(edit, level-vecBits, tailnode)
	}
	ret.children[subidx] = nodeToInsert
	return ret
}

func (t *vecTree) cons(val Value) *vecTree {
	if t.cnt-t.tailoff() < vecWidth {
		newTail := make([]Value, len(t.tail)+1)
		copy(newTail, t.tail)
		newTail[len(t.tail)] = val
		return &vecTree{cnt: t.cnt + 1, shift: t.shift, root: t.root, tail: newTail}
	}
	tailnode := newLeafNode(nil, t.tail)
	newshift := t.shift
	var newroot *vecNode
	if rootOverflow(t.cnt, t.shift) {
		newroot = newBranch(nil)
		newroot.children[0] = t.root
		newroot.children[1] = newPath(nil, t.shift, tailnode)
		newshift += vecBits
	} else {
		newroot = pushTail(nil, t.cnt, t.shift, t.root, tailnode)
	}
	return &vecTree{cnt: t.cnt + 1, shift: newshift, root: newroot, tail: []Value{val}}
}

func doAssoc(edit *vecEdit, level uint, node *vecNode, i int, val Value) *vecNode {
	ret := node.editable(edit)
	if level == 0 {
		ret.values[i&vecMask] = val
		return ret
	}
	subidx := (i >> level) & vecMask
	ret.children[subidx] = doAssoc(edit, level-vecBits, ret.children[subidx], i, val)
	return ret
}

func (t *vecTree) assocN(i int, val Value) *vecTree {
	if i == t.cnt {
		return t.cons(val)
	}
	if i < 0 || i >= t.cnt {
		panic("vector index out of range")
	}
	if i >= t.tailoff() {
		newTail := append([]Value(nil), t.tail...)
		newTail[i&vecMask] = val
		return &vecTree{cnt: t.cnt, shift: t.shift, root: t.root, tail: newTail}
	}
	return &vecTree{
		cnt:   t.cnt,
		shift: t.shift,
		root:  doAssoc(nil, t.shift, t.root, i, val),
		tail:  t.tail,
	}
}

func popTail(edit *vecEdit, cnt int, level uint, node *vecNode) *vecNode {
	subidx := ((cnt - 2) >> level) & vecMask
	if level > vecBits {
		newchild := popTail(edit, cnt, level-vecBits, node.children[subidx])
		if newchild == nil && subidx == 0 {
			return nil
		}
		ret := node.editable(edit)
		ret.children[subidx] = newchild
		return ret
	}
	if subidx == 0 {
		return nil
	}
	ret := node.editable(edit)
	ret.children[subidx] = nil
	return ret
}

func (t *vecTree) pop() *vecTree {
	if t.cnt == 0 {
		panic("Can't pop empty vector")
	}
	if t.cnt == 1 {
		return emptyVecTree
	}
	if t.cnt-t.tailoff() > 1 {
		newTail := make([]Value, len(t.tail)-1)
		copy(newTail, t.tail)
		return &vecTree{cnt: t.cnt - 1, shift: t.shift, root: t.root, tail: newTail}
	}
	newtail := append([]Value(nil), t.arrayFor(t.cnt-2)...)
	newroot := popTail(nil, t.cnt, t.shift, t.root)
	newshift := t.shift
	if newroot == nil {
		newroot = emptyVecRoot
	}
	if t.shift > vecBits && newroot.children[1] == nil {
		newroot = newroot.children[0]
		newshift -= vecBits
	}
	return &vecTree{cnt: t.cnt - 1, shift: newshift, root: newroot, tail: newtail}
}

func (t *vecTree) asTransient() *transientVectorData {
	edit := &vecEdit{alive: true}
	tail := make([]Value, vecWidth)
	copy(tail, t.tail)
	return &transientVectorData{
		cnt:   t.cnt,
		shift: t.shift,
		root:  t.root.clone(edit),
		tail:  tail,
		edit:  edit,
	}
}

type transientVectorData struct {
	cnt   int
	shift uint
	root  *vecNode
	tail  []Value
	edit  *vecEdit
}

func (d *transientVectorData) ensureEditable() {
	if d == nil || d.edit == nil || !d.edit.alive {
		panic("Transient used after persistent! call")
	}
}

func (d *transientVectorData) tailoff() int { return vecTailoff(d.cnt) }

func (d *transientVectorData) arrayFor(i int) []Value {
	return arrayFor(d.cnt, d.shift, d.root, d.tail, i)
}

func (d *transientVectorData) get(i int) Value {
	d.ensureEditable()
	return d.arrayFor(i)[i&vecMask]
}

func (d *transientVectorData) conj(val Value) {
	d.ensureEditable()
	if d.cnt-d.tailoff() < vecWidth {
		d.tail[d.cnt&vecMask] = val
		d.cnt++
		return
	}
	tailnode := newLeafNode(d.edit, d.tail)
	newTail := make([]Value, vecWidth)
	newTail[0] = val
	newshift := d.shift
	var newroot *vecNode
	if rootOverflow(d.cnt, d.shift) {
		newroot = newBranch(d.edit)
		newroot.children[0] = d.root
		newroot.children[1] = newPath(d.edit, d.shift, tailnode)
		newshift += vecBits
	} else {
		newroot = pushTail(d.edit, d.cnt, d.shift, d.root, tailnode)
	}
	d.root = newroot
	d.shift = newshift
	d.tail = newTail
	d.cnt++
}

func (d *transientVectorData) assoc(i int, val Value) {
	d.ensureEditable()
	if i < 0 || i > d.cnt {
		panic("assoc! index out of bounds")
	}
	if i == d.cnt {
		d.conj(val)
		return
	}
	if i >= d.tailoff() {
		d.tail[i&vecMask] = val
		return
	}
	d.root = doAssoc(d.edit, d.shift, d.root, i, val)
}

func (d *transientVectorData) pop() {
	d.ensureEditable()
	if d.cnt == 0 {
		panic("Can't pop empty vector")
	}
	if d.cnt == 1 {
		d.cnt = 0
		d.shift = vecBits
		d.root = newBranch(d.edit)
		d.tail = make([]Value, vecWidth)
		return
	}
	if d.cnt-d.tailoff() > 1 {
		d.cnt--
		d.tail[d.cnt&vecMask] = Value{}
		return
	}
	newtail := append([]Value(nil), d.arrayFor(d.cnt-2)...)
	newroot := popTail(d.edit, d.cnt, d.shift, d.root)
	newshift := d.shift
	if newroot == nil {
		newroot = newBranch(d.edit)
	}
	if d.shift > vecBits && newroot.children[1] == nil {
		newroot = newroot.children[0].editable(d.edit)
		newshift -= vecBits
	}
	tail := make([]Value, vecWidth)
	copy(tail, newtail)
	d.tail = tail
	d.root = newroot
	d.shift = newshift
	d.cnt--
}

func (d *transientVectorData) persistent() Value {
	d.ensureEditable()
	d.edit.alive = false
	n := d.cnt - d.tailoff()
	tail := make([]Value, n)
	copy(tail, d.tail)
	tree := &vecTree{cnt: d.cnt, shift: d.shift, root: d.root, tail: tail}
	return newVectorFromTree(tree, 0, d.cnt)
}

var (
	emptyVecRoot     = newBranch(nil)
	emptyVecTree     = &vecTree{shift: vecBits, root: emptyVecRoot}
	emptyVectorValue = Value{impl: &vectorImpl{tree: emptyVecTree}}
)
