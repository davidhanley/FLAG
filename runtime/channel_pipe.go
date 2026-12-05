package runtime

import (
	"bufio"
	"os"
)

const pipeBufferSize = 32

// ChannelPipeMap applies fn to each value on inch, sending results to a new
// buffered output channel. Non-blocking: returns the output channel immediately.
func channelPipeKWArgs(extras []Value) (target, buffer Value) {
	return seqTargetFromKVs(StripLeadingAmpersand(extras))
}

func channelPipeEmit(next func() (Value, bool), target, buffer Value) Value {
	if IsNil(target) {
		target = typeChannel
	}
	if Eq(target, typeChannel) && IsNil(buffer) {
		buffer = NewLong(int64(pipeBufferSize))
	}
	return emitNext(next, target, buffer, false)
}

func ChannelPipeMap(fn, inch Value, extras ...Value) Value {
	if !isType[*channelImpl](inch) {
		panic("channel-map: second argument must be a channel")
	}
	target, buffer := channelPipeKWArgs(extras)
	return channelPipeEmit(func() (Value, bool) {
		v := ChannelReceive(inch)
		if IsNil(v) {
			return Value{}, false
		}
		return Call(fn, v), true
	}, target, buffer)
}

// ChannelPipeFilter sends values from inch to a new output channel only when
// pred returns truthy. Non-blocking: returns the output channel immediately.
func ChannelPipeFilter(pred, inch Value, extras ...Value) Value {
	if !isType[*channelImpl](inch) {
		panic("channel-filter: second argument must be a channel")
	}
	target, buffer := channelPipeKWArgs(extras)
	return channelPipeEmit(func() (Value, bool) {
		for {
			v := ChannelReceive(inch)
			if IsNil(v) {
				return Value{}, false
			}
			if IsTruthy(Call(pred, v)) {
				return v, true
			}
		}
	}, target, buffer)
}

// ChannelPipeReduce drains inch, folding with fn(acc, v).
// Blocking: returns the final accumulated value.
func ChannelPipeReduce(fn, init, inch Value) Value {
	if !isType[*channelImpl](inch) {
		panic("channel-reduce: third argument must be a channel")
	}
	acc := init
	for {
		v := ChannelReceive(inch)
		if IsNil(v) {
			return acc
		}
		acc = Call(fn, acc, v)
		if IsReduced(acc) {
			return Unreduced(acc)
		}
	}
}

// ChannelLinesPipe reads lines from source (a string path or TagFile value)
// and sends each line as a string Value on a new buffered channel.
// The channel is terminated when all lines have been read.
// Non-blocking: returns the output channel immediately.
func ChannelLinesPipe(source Value, extras ...Value) Value {
	target, buffer := channelPipeKWArgs(extras)
	capn := pipeBufferSize
	if !IsNil(buffer) {
		capn = mapBufferSize(buffer)
	}
	out := newChannelValue(make(chan Value, capn))
	if isType[*fileImpl](source) {
		fo := source.FileObject()
		go func() {
			fo.mu.Lock()
			if fo.closed || fo.File == nil {
				fo.mu.Unlock()
				panic("channel-lines: file is closed")
			}
			scanner := bufio.NewScanner(fo.File)
			fo.mu.Unlock()
			for scanner.Scan() {
				if !ChannelSend(out, NewString(scanner.Text())).Bool() {
					return
				}
			}
			ChannelClose(out)
		}()
		return channelPipeLinesResult(out, target)
	}
	path, ok := source.impl.asIdent(source)
	if !ok {
		panic("channel-lines: source must be a string path or file")
	}
	f, err := os.Open(path)
	if err != nil {
		panic("channel-lines: cannot open file: " + err.Error())
	}
	go func() {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			if !ChannelSend(out, NewString(scanner.Text())).Bool() {
				return
			}
		}
		ChannelClose(out)
	}()
	return channelPipeLinesResult(out, target)
}

func channelPipeLinesResult(out, target Value) Value {
	if IsNil(target) || Eq(target, typeChannel) {
		return out
	}
	return emitNext(func() (Value, bool) {
		v := ChannelReceive(out)
		if IsNil(v) {
			return Value{}, false
		}
		return v, true
	}, target, NilValue, false)
}
