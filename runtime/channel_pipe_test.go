package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

// makeTestPipeChan returns a closed, pre-filled channel Value ready for pipeline tests.
func makeTestPipeChan(vals ...Value) Value {
	ch := MakeChannel(NewLong(int64(len(vals) + 1)))
	for _, v := range vals {
		ChannelSend(ch, v)
	}
	ChannelClose(ch)
	return ch
}

// collectPipe drains a pipeline output channel into a slice.
func collectPipe(ch Value) []Value {
	var out []Value
	for {
		v := ChannelReceive(ch)
		if IsNil(v) {
			return out
		}
		out = append(out, v)
	}
}

func TestChannelClose_Idempotent(t *testing.T) {
	ch := MakeChannel(NewLong(1))
	ChannelClose(ch)
	ChannelClose(ch) // must not panic
}

func TestChannelReceive_ClosedReturnsNil(t *testing.T) {
	ch := MakeChannel(NewLong(1))
	ChannelSend(ch, NewLong(42))
	ChannelClose(ch)
	v1 := ChannelReceive(ch)
	if !isType[longImpl](v1) || v1.Long() != 42 {
		t.Fatalf("expected 42, got %v", v1)
	}
	v2 := ChannelReceive(ch)
	if !IsNil(v2) {
		t.Fatalf("expected nil on closed channel, got tag %v", TypeOf(v2))
	}
}

func TestChannelSend_ReturnsFalseAfterClose(t *testing.T) {
	ch := MakeChannel(NewLong(1))
	ChannelClose(ch)
	sent := ChannelSend(ch, NewLong(99))
	if !isType[boolImpl](sent) || sent.Bool() {
		t.Fatalf("expected false after close, got %v", sent)
	}
}

func TestPipeMap(t *testing.T) {
	inch := makeTestPipeChan(NewLong(1), NewLong(2), NewLong(3))
	double := NewFunction(func(args ...Value) Value { return NewLong(args[0].Long() * 2) })
	got := collectPipe(ChannelPipeMap(double, inch))
	if len(got) != 3 || got[0].Long() != 2 || got[1].Long() != 4 || got[2].Long() != 6 {
		t.Fatalf("channel-map unexpected: %v", got)
	}
}

func TestPipeFilter(t *testing.T) {
	inch := makeTestPipeChan(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	even := NewFunction(func(args ...Value) Value { return NewBool(args[0].Long()%2 == 0) })
	got := collectPipe(ChannelPipeFilter(even, inch))
	if len(got) != 2 || got[0].Long() != 2 || got[1].Long() != 4 {
		t.Fatalf("channel-filter unexpected: %v", got)
	}
}

func TestPipeMapKwargs(t *testing.T) {
	double := NewFunction(func(args ...Value) Value { return NewLong(args[0].Long() * 2) })
	inch := makeTestPipeChan(NewLong(1), NewLong(2), NewLong(3))
	ch := ChannelPipeMap(double, inch)
	if cap(ch.ChannelObject().data) != pipeBufferSize {
		t.Fatalf("default pipe buffer %d", cap(ch.ChannelObject().data))
	}
	if collectPipe(ch)[2].Long() != 6 {
		t.Fatalf("default pipe map values")
	}

	inch = makeTestPipeChan(NewLong(1), NewLong(2))
	ch = ChannelPipeMap(double, inch, AmpersandSymbol(), kwSeqBufferSize, NewLong(8))
	if cap(ch.ChannelObject().data) != 8 {
		t.Fatalf("buffer-size cap %d", cap(ch.ChannelObject().data))
	}

	inch = makeTestPipeChan(NewLong(1), NewLong(2), NewLong(3))
	arr := ChannelPipeMap(double, inch, AmpersandSymbol(), kwSeqTarget, typeArray)
	if !isType[*arrayImpl](arr) || arr.String() != "[2 4 6]" {
		t.Fatalf("channel-map :target :array: %s", arr)
	}

	inch = makeTestPipeChan(NewLong(1), NewLong(2))
	vec := ChannelPipeMap(double, inch, kwSeqTarget, typeVector)
	if !Eq(vec, NewVector(NewLong(2), NewLong(4))) {
		t.Fatalf("channel-map vector without &: %s", vec)
	}
}

func TestPipeFilterKwargs(t *testing.T) {
	even := NewFunction(func(args ...Value) Value { return NewBool(args[0].Long()%2 == 0) })
	inch := makeTestPipeChan(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	got := ChannelPipeFilter(even, inch, AmpersandSymbol(), kwSeqTarget, typeList)
	if !Eq(got, NewList(NewLong(2), NewLong(4))) {
		t.Fatalf("channel-filter list: %s", got)
	}
}

func TestPipeReduce(t *testing.T) {
	inch := makeTestPipeChan(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	add := NewFunction(func(args ...Value) Value { return NewLong(args[0].Long() + args[1].Long()) })
	result := ChannelPipeReduce(add, NewLong(0), inch)
	if result.Long() != 10 {
		t.Fatalf("channel-reduce expected 10, got %v", result.Long())
	}
}

func TestLinesPipe_FromPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lines.txt")
	if err := os.WriteFile(path, []byte("package runtime\nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ch := ChannelLinesPipe(NewString(path))
	got := collectPipe(ch)
	if len(got) != 2 {
		t.Fatalf("channel-lines got %d lines, want 2", len(got))
	}
	if !isType[*stringImpl](got[0]) || got[0].StringValue() != "package runtime" {
		t.Fatalf("unexpected first line: %q", got[0].StringValue())
	}
	if got[1].StringValue() != "second" {
		t.Fatalf("unexpected second line: %q", got[1].StringValue())
	}
}
