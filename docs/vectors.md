# Persistent vectors

Part of **[The FLAG Book](flag-book.md)**.

FLAG vectors (`| 1 2 3 |`, `vector?`) are a **Clojure-style 32-way trie plus
tail**, not a Go slice. Arrays (`[]`) stay slices: cheap to share a prefix,
illegal to persistent-`conj` (use a transient or a vector). Vectors are for cheap **append**, **pop** (end), and
**assoc** at an index.

This is FLAG-owned code in `runtime/vector_tree.go`. It is not the HAMT
(`docs/hamt.md`): HAMTs key by hash, vectors key by index.

## Shape

- `cnt` — number of elements in the tree+tail
- `shift` — 5, 10, 15, … (5 bits per trie level)
- `root` — branch nodes of 32 children; leaves hold 32 values
- `tail` — the last 0–32 values, so append usually copies only the tail

`nth` / `get` walk O(log₃₂ n) nodes, then an index in a 32-wide array.
`conj` copies the tail when it has room; a full tail is pushed as a leaf
(path copy). `assoc` copies the path to that leaf or the tail. `pop` shrinks
the tail or pulls the last leaf back out of the tree.

The previous vector is unchanged. Two vectors with the same values are `=`.

`rest` and `drop` keep vector type as a **view** (start offset over the same
tree). Clojure `rest` of a vector is a seq; FLAG keeps a vector so `rest`
stays cheap and typed. `pop` on a full vector pops the trie; on a view it
only shortens the window.

## Transients

`(transient | … |)` clones the root, copies the tail into a 32-slot buffer,
and mutates owned nodes in place (same session stamp as the HAMT).
`persistent!` freezes the session and trims the tail. See
[transients.md](transients.md).

`into` onto a vector uses transients internally.

## Arrays vs vectors

| | Array `[]` | Vector `\| \|` |
|---|---|---|
| Persistent `conj` | error (use `conj!` / vector) | O(log₃₂ n) path / tail |
| Transient | growable slice, min cap 8 | trie + 32-slot tail |
| `rest` / `drop` | slice share | offset view over the trie |
