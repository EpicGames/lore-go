// Copyright Epic Games, Inc. All Rights Reserved.

package types

import (
	"testing"
	"unsafe"
)

// overwriteLoreString simulates the native library freeing and reusing the
// memory behind a LoreString after the callback returns.
func overwriteLoreString(s LoreString) {
	for i, b := 0, unsafe.Slice((*byte)(unsafe.Pointer(s.ptr)), s.Length); i < len(b); i++ {
		b[i] = 'X'
	}
}

func TestTraceLocationArrayCloneCopiesStrings(t *testing.T) {
	want := []LoreTraceLocation{
		{File: "src/branch/info.rs", Line: 131, Column: 62, Context: "branch info"},
		{File: "src/lib.rs", Line: 7, Column: 1},
	}
	arr, cleanup := NewLoreTraceLocationArray(want)
	defer cleanup()

	got := arr.Clone()
	first := arr.Get(0)

	for _, e := range unsafe.Slice((*LoreTraceLocationFFI)(unsafe.Pointer(arr.Ptr)), arr.Count) {
		overwriteLoreString(e.File)
		overwriteLoreString(e.Context)
	}

	if len(got) != len(want) {
		t.Fatalf("Clone returned %d elements, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Clone()[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	if first != want[0] {
		t.Errorf("Get(0) = %+v, want %+v", first, want[0])
	}
}
