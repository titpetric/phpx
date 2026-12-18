package runner

import (
	"fmt"
	"time"
)

// This file is the runtime's memory accounting: the walk over the live roots
// behind memory_get_usage(), the request baseline a host folds in, and the
// limit check the statement loop and the host-call burst guard run. The size
// estimation it walks with is in memory.go.

const (
	// memSampleCost is the walk cost above which a usage read reuses the last
	// estimate instead of walking again. A suite checkpoints memory every 256
	// statements, and a sub-millisecond walk at that cadence is most of the
	// run, so the threshold reads a tenth of a millisecond.
	memSampleCost = 100 * time.Microsecond
	// memSampleFloor is the shortest gap between two walks of an expensive heap.
	memSampleFloor = 10 * time.Millisecond
	// memSampleFactor scales that gap with the walk's own cost, so an expensive
	// heap spends a small and bounded share of its time being measured.
	memSampleFactor = 32
)

// MemoryUsage returns request-scoped bytes, walking the live roots.
func (rt *Runtime) MemoryUsage() int64 {
	return rt.sampleMemory()
}

// MemoryPeak returns the high-water mark, refreshed when a read walks.
func (rt *Runtime) MemoryPeak() int64 {
	rt.sampleMemory()
	return rt.memPeak
}

// sampleMemory walks unless the last walk was expensive and recent.
func (rt *Runtime) sampleMemory() int64 {
	if rt.memWalkCost >= memSampleCost {
		gap := time.Duration(memSampleFactor) * rt.memWalkCost
		if gap < memSampleFloor {
			gap = memSampleFloor
		}
		if !rt.memWalkAt.IsZero() && time.Since(rt.memWalkAt) < gap {
			return rt.lastMemoryUsage()
		}
	}
	start := time.Now()
	total := rt.MemoryWalk()
	rt.memWalkCost = time.Since(start)
	rt.memWalkAt = start
	return total
}

// MemoryLimit returns the configured memory limit.
func (rt *Runtime) MemoryLimit() Size {
	return rt.opts.MemoryLimit
}

// CompiledTree reports the programs, expressions and heap the tree costs.
func (rt *Runtime) CompiledTree() (programs, expressions int, heap int64) {
	return rt.includeCache.Len(), rt.exprCache.Len(), rt.includeCache.Precompiled()
}

// Precompiled reports whether this runtime precompiles.
func (rt *Runtime) Precompiled() bool { return rt.opts.Precompile }

// AccountRequest folds host-owned request values into the baseline the memory
// walk starts from, as an estimate only.
func (rt *Runtime) AccountRequest(values ...any) {
	visited := newVisitedSet()
	for _, v := range values {
		rt.memBase += deepSize(v, visited)
	}
}

// MemoryWalk recomputes live usage from the roots: the interpreter frame
// stack, globals, class statics, and any running flat VM's live values.
// A visited set keyed on container identity counts a value reachable through
// more than one variable once and terminates cycles. The result refreshes the
// cached usage and the peak.
func (rt *Runtime) MemoryWalk() int64 {
	visited := rt.walkVisited()
	if rt.foldFootprint {
		rt.foldFootprint = false
		if c, ok := rt.ctx.Value(requestContextKey{}).(Context); ok {
			rt.memBase += c.memoryFootprint(visited)
		}
	}
	total := runtimeBaseline + rt.memBase
	for _, scope := range rt.frames {
		for name, val := range scope.vars {
			// Double-underscore slots are interpreter bookkeeping, not PHP
			// variables (the DefinedVars rule).
			if len(name) >= 2 && name[:2] == "__" {
				continue
			}
			total += 16 + int64(len(name)) + deepSize(val, visited)
		}
	}
	for _, val := range rt.globals {
		total += deepSize(val, visited)
	}
	rt.auto.Range(func(_ string, val any) {
		total += deepSize(val, visited)
	})
	for _, bag := range rt.classStatics {
		for name, val := range bag {
			total += 16 + int64(len(name)) + deepSize(val, visited)
		}
	}
	for _, bag := range rt.funcStatics {
		for name, val := range bag {
			total += 16 + int64(len(name)) + deepSize(val, visited)
		}
	}
	// A running flat VM reports its live values through a callback that escapes
	// the walk's frame, so its sum lands on a field. A captured stack total
	// would move to the heap and allocate on every walk, even with no VM.
	rt.memVMTotal = 0
	for _, walk := range rt.vmWalkers {
		walk(rt.walkVMValue)
	}
	total += rt.memVMTotal
	rt.clearWalkVisited()
	rt.memUsage = total
	rt.memPending = 0
	if total > rt.memPeak {
		rt.memPeak = total
	}
	return total
}

// lastMemoryUsage returns the cached result of the last walk, never walking again.
func (rt *Runtime) lastMemoryUsage() int64 {
	if rt.memUsage < runtimeBaseline {
		return runtimeBaseline
	}
	return rt.memUsage
}

// checkMemory reports a RuntimeException past MemoryLimit, nil when it holds zero.
func (rt *Runtime) checkMemory() error {
	if rt.opts.MemoryLimit <= 0 {
		return nil
	}
	// The limit reads the sampled estimate: a heap expensive enough to walk
	// pays for it at most once per gap, and the check keeps the same cadence.
	if usage := rt.sampleMemory(); rt.opts.MemoryLimit.Exceeds(usage) {
		return NewRuntimeException(fmt.Sprintf("Allowed memory size of %d bytes exhausted (%d bytes in use)", rt.opts.MemoryLimit.Bytes(), usage), 0)
	}
	return nil
}
