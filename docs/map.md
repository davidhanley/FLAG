# `map`

Part of **[The FLAG Book](flag-book.md)** (chapter 2 companion).

`(map f colls…)` applies `f` across one or more sequences, stopping at the
shortest input. By default the result is an **array**, or a **lazy-list** when
every input is lazy (`:lazy-list` or an infinite `:range`).

Call-site `&` selects a destination with keyword args:

```clojure
(map inc [1 2 3])                         ;; [2 3 4]   :array
(map inc (range))                         ;; lazy-list
(map inc [1 2 3] & :target :vector)       ;; | 2 3 4 |
(map inc [1 2 3] & :target :list)         ;; (2 3 4)
(map inc [1 2 3] & :target :array)        ;; [2 3 4] even if inputs are lazy
(map inc [1 2 3] & :target :lazy-list)    ;; lazy even if inputs are arrays
(map inc [1 2 3] & :target :channel)      ;; unbuffered channel of 2, 3, 4
(map inc [1 2 3] & :target :channel :buffer-size 8)
(map + [1 2 3] [10 20] & :target :vector) ;; | 11 22 |
(apply map [inc [1 2 3] & :target :vector])
(apply map [inc [1 2 3]] & :target :vector)
(apply map inc [[1 2 3]] & :target :vector)
```

## `:target`

| Value | Result |
|-------|--------|
| omitted | array, or lazy-list when every input is lazy |
| `:array` | eager array (realizes lazy inputs) |
| `:vector` | persistent vector |
| `:list` | linked list |
| `:lazy-list` | lazy list (does not realize infinite inputs) |
| `:channel` | output channel; producer runs on a goroutine |

Unknown `:target` panics. Empty/`nil` inputs yield an empty collection of that
kind (a closed empty channel for `:channel`).

Without `&`, extra arguments are more sequences — `(map inc xs :target :vector)`
tries to seq over the keyword.

## `:buffer-size`

Only valid with `:target :channel`. A non-negative integer capacity, same rules
as `make-channel`. Omitted → unbuffered (`0`). The producer is asynchronous, so
an unbuffered result is still safe to receive on the caller.

## Compiler / runtime

Expression `(map …)` lowers to `flagrt.Map(...)`. Mixed rest + kwargs use the
`&` sentinel (`SplitRestKWArgs`). The function value is `flagrt.FnMap`.

The same emit helpers (`emitNext` / `emitCollected` in `runtime/seq_target.go`)
are used by `filter`, `take`, `take-while`, `remove`, `keep`, `map-indexed`,
`keep-indexed`, `distinct`, `flatten`, `interpose`, `interleave`, `mapcat`,
`concat`, `partition*`, `pmap`, and `async/channel-map` / `channel-filter` /
`channel-lines`.
