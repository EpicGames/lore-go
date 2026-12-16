// Copyright Epic Games, Inc. All Rights Reserved.

package types

import (
	"encoding/hex"
	"fmt"
	"runtime"
	"unsafe"
)

type LoreTraceLocationArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreTraceLocationArray = []LoreTraceLocation

func (arr LoreTraceLocationArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreTraceLocationArrayFFI) Get(index int) LoreTraceLocation {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreTraceLocationFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreTraceLocationArrayFFI) Clone() []LoreTraceLocation {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreTraceLocationFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreTraceLocation, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreTraceLocationArray(arr []LoreTraceLocation) (LoreTraceLocationArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreTraceLocationArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreTraceLocationFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreTraceLocation(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreTraceLocationArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreInstanceIdArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreInstanceIdArray = []LoreInstanceId

func (arr LoreInstanceIdArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreInstanceIdArrayFFI) Get(index int) LoreInstanceId {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreInstanceId)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index]
}

func (arr LoreInstanceIdArrayFFI) Clone() []LoreInstanceId {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	cDataSlice := unsafe.Slice((*LoreInstanceId)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreInstanceId, arr.Count)
	copy(result, cDataSlice)
	return result
}

func NewLoreInstanceIdArray(arr []LoreInstanceId) (LoreInstanceIdArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreInstanceIdArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type is FFI-compatible (primitive, enum, or alias); copy directly.
	ffiArray := make([]LoreInstanceId, len(arr))
	copy(ffiArray, arr)

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		pinner.Unpin()
	}

	return LoreInstanceIdArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreBranchPointArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreBranchPointArray = []LoreBranchPoint

func (arr LoreBranchPointArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreBranchPointArrayFFI) Get(index int) LoreBranchPoint {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreBranchPointFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreBranchPointArrayFFI) Clone() []LoreBranchPoint {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreBranchPointFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreBranchPoint, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreBranchPointArray(arr []LoreBranchPoint) (LoreBranchPointArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreBranchPointArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreBranchPointFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreBranchPoint(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreBranchPointArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreSharedStoreListItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreSharedStoreListItemArray = []LoreSharedStoreListItem

func (arr LoreSharedStoreListItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreSharedStoreListItemArrayFFI) Get(index int) LoreSharedStoreListItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreSharedStoreListItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreSharedStoreListItemArrayFFI) Clone() []LoreSharedStoreListItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreSharedStoreListItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreSharedStoreListItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreSharedStoreListItemArray(arr []LoreSharedStoreListItem) (LoreSharedStoreListItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreSharedStoreListItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreSharedStoreListItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreSharedStoreListItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreSharedStoreListItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreMetadataTypeArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreMetadataTypeArray = []LoreMetadataType

func (arr LoreMetadataTypeArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreMetadataTypeArrayFFI) Get(index int) LoreMetadataType {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreMetadataType)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index]
}

func (arr LoreMetadataTypeArrayFFI) Clone() []LoreMetadataType {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	cDataSlice := unsafe.Slice((*LoreMetadataType)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreMetadataType, arr.Count)
	copy(result, cDataSlice)
	return result
}

func NewLoreMetadataTypeArray(arr []LoreMetadataType) (LoreMetadataTypeArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreMetadataTypeArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type is FFI-compatible (primitive, enum, or alias); copy directly.
	ffiArray := make([]LoreMetadataType, len(arr))
	copy(ffiArray, arr)

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		pinner.Unpin()
	}

	return LoreMetadataTypeArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreUint32ArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreUint32Array = []uint32

func (arr LoreUint32ArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreUint32ArrayFFI) Get(index int) uint32 {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*uint32)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index]
}

func (arr LoreUint32ArrayFFI) Clone() []uint32 {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	cDataSlice := unsafe.Slice((*uint32)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]uint32, arr.Count)
	copy(result, cDataSlice)
	return result
}

func NewLoreUint32Array(arr []uint32) (LoreUint32ArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreUint32ArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type is FFI-compatible (primitive, enum, or alias); copy directly.
	ffiArray := make([]uint32, len(arr))
	copy(ffiArray, arr)

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		pinner.Unpin()
	}

	return LoreUint32ArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStoragePutItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStoragePutItemArray = []LoreStoragePutItem

func (arr LoreStoragePutItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStoragePutItemArrayFFI) Get(index int) LoreStoragePutItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStoragePutItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStoragePutItemArrayFFI) Clone() []LoreStoragePutItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStoragePutItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStoragePutItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStoragePutItemArray(arr []LoreStoragePutItem) (LoreStoragePutItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStoragePutItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStoragePutItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStoragePutItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStoragePutItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageGetItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageGetItemArray = []LoreStorageGetItem

func (arr LoreStorageGetItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageGetItemArrayFFI) Get(index int) LoreStorageGetItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageGetItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageGetItemArrayFFI) Clone() []LoreStorageGetItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageGetItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageGetItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageGetItemArray(arr []LoreStorageGetItem) (LoreStorageGetItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageGetItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageGetItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageGetItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageGetItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageGetResolvedItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageGetResolvedItemArray = []LoreStorageGetResolvedItem

func (arr LoreStorageGetResolvedItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageGetResolvedItemArrayFFI) Get(index int) LoreStorageGetResolvedItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageGetResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageGetResolvedItemArrayFFI) Clone() []LoreStorageGetResolvedItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageGetResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageGetResolvedItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageGetResolvedItemArray(arr []LoreStorageGetResolvedItem) (LoreStorageGetResolvedItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageGetResolvedItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageGetResolvedItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageGetResolvedItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageGetResolvedItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStoragePutResolvedItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStoragePutResolvedItemArray = []LoreStoragePutResolvedItem

func (arr LoreStoragePutResolvedItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStoragePutResolvedItemArrayFFI) Get(index int) LoreStoragePutResolvedItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStoragePutResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStoragePutResolvedItemArrayFFI) Clone() []LoreStoragePutResolvedItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStoragePutResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStoragePutResolvedItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStoragePutResolvedItemArray(arr []LoreStoragePutResolvedItem) (LoreStoragePutResolvedItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStoragePutResolvedItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStoragePutResolvedItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStoragePutResolvedItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStoragePutResolvedItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageGetMetadataItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageGetMetadataItemArray = []LoreStorageGetMetadataItem

func (arr LoreStorageGetMetadataItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageGetMetadataItemArrayFFI) Get(index int) LoreStorageGetMetadataItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageGetMetadataItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageGetMetadataItemArrayFFI) Clone() []LoreStorageGetMetadataItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageGetMetadataItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageGetMetadataItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageGetMetadataItemArray(arr []LoreStorageGetMetadataItem) (LoreStorageGetMetadataItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageGetMetadataItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageGetMetadataItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageGetMetadataItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageGetMetadataItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageObliterateItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageObliterateItemArray = []LoreStorageObliterateItem

func (arr LoreStorageObliterateItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageObliterateItemArrayFFI) Get(index int) LoreStorageObliterateItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageObliterateItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageObliterateItemArrayFFI) Clone() []LoreStorageObliterateItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageObliterateItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageObliterateItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageObliterateItemArray(arr []LoreStorageObliterateItem) (LoreStorageObliterateItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageObliterateItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageObliterateItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageObliterateItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageObliterateItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageMutableLoadItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageMutableLoadItemArray = []LoreStorageMutableLoadItem

func (arr LoreStorageMutableLoadItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageMutableLoadItemArrayFFI) Get(index int) LoreStorageMutableLoadItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageMutableLoadItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageMutableLoadItemArrayFFI) Clone() []LoreStorageMutableLoadItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageMutableLoadItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageMutableLoadItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageMutableLoadItemArray(arr []LoreStorageMutableLoadItem) (LoreStorageMutableLoadItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageMutableLoadItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageMutableLoadItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageMutableLoadItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageMutableLoadItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageMutableStoreItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageMutableStoreItemArray = []LoreStorageMutableStoreItem

func (arr LoreStorageMutableStoreItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageMutableStoreItemArrayFFI) Get(index int) LoreStorageMutableStoreItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageMutableStoreItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageMutableStoreItemArrayFFI) Clone() []LoreStorageMutableStoreItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageMutableStoreItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageMutableStoreItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageMutableStoreItemArray(arr []LoreStorageMutableStoreItem) (LoreStorageMutableStoreItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageMutableStoreItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageMutableStoreItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageMutableStoreItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageMutableStoreItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageMutableCompareAndSwapItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageMutableCompareAndSwapItemArray = []LoreStorageMutableCompareAndSwapItem

func (arr LoreStorageMutableCompareAndSwapItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageMutableCompareAndSwapItemArrayFFI) Get(index int) LoreStorageMutableCompareAndSwapItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageMutableCompareAndSwapItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageMutableCompareAndSwapItemArrayFFI) Clone() []LoreStorageMutableCompareAndSwapItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageMutableCompareAndSwapItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageMutableCompareAndSwapItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageMutableCompareAndSwapItemArray(arr []LoreStorageMutableCompareAndSwapItem) (LoreStorageMutableCompareAndSwapItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageMutableCompareAndSwapItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageMutableCompareAndSwapItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageMutableCompareAndSwapItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageMutableCompareAndSwapItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageMutableListItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageMutableListItemArray = []LoreStorageMutableListItem

func (arr LoreStorageMutableListItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageMutableListItemArrayFFI) Get(index int) LoreStorageMutableListItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageMutableListItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageMutableListItemArrayFFI) Clone() []LoreStorageMutableListItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageMutableListItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageMutableListItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageMutableListItemArray(arr []LoreStorageMutableListItem) (LoreStorageMutableListItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageMutableListItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageMutableListItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageMutableListItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageMutableListItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageCopyItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageCopyItemArray = []LoreStorageCopyItem

func (arr LoreStorageCopyItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageCopyItemArrayFFI) Get(index int) LoreStorageCopyItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageCopyItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageCopyItemArrayFFI) Clone() []LoreStorageCopyItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageCopyItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageCopyItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageCopyItemArray(arr []LoreStorageCopyItem) (LoreStorageCopyItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageCopyItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageCopyItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageCopyItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageCopyItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStoragePutFileItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStoragePutFileItemArray = []LoreStoragePutFileItem

func (arr LoreStoragePutFileItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStoragePutFileItemArrayFFI) Get(index int) LoreStoragePutFileItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStoragePutFileItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStoragePutFileItemArrayFFI) Clone() []LoreStoragePutFileItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStoragePutFileItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStoragePutFileItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStoragePutFileItemArray(arr []LoreStoragePutFileItem) (LoreStoragePutFileItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStoragePutFileItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStoragePutFileItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStoragePutFileItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStoragePutFileItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageGetFileItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageGetFileItemArray = []LoreStorageGetFileItem

func (arr LoreStorageGetFileItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageGetFileItemArrayFFI) Get(index int) LoreStorageGetFileItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageGetFileItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageGetFileItemArrayFFI) Clone() []LoreStorageGetFileItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageGetFileItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageGetFileItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageGetFileItemArray(arr []LoreStorageGetFileItem) (LoreStorageGetFileItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageGetFileItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageGetFileItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageGetFileItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageGetFileItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStoragePutFileResolvedItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStoragePutFileResolvedItemArray = []LoreStoragePutFileResolvedItem

func (arr LoreStoragePutFileResolvedItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStoragePutFileResolvedItemArrayFFI) Get(index int) LoreStoragePutFileResolvedItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStoragePutFileResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStoragePutFileResolvedItemArrayFFI) Clone() []LoreStoragePutFileResolvedItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStoragePutFileResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStoragePutFileResolvedItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStoragePutFileResolvedItemArray(arr []LoreStoragePutFileResolvedItem) (LoreStoragePutFileResolvedItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStoragePutFileResolvedItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStoragePutFileResolvedItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStoragePutFileResolvedItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStoragePutFileResolvedItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageGetFileResolvedItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageGetFileResolvedItemArray = []LoreStorageGetFileResolvedItem

func (arr LoreStorageGetFileResolvedItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageGetFileResolvedItemArrayFFI) Get(index int) LoreStorageGetFileResolvedItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageGetFileResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageGetFileResolvedItemArrayFFI) Clone() []LoreStorageGetFileResolvedItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageGetFileResolvedItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageGetFileResolvedItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageGetFileResolvedItemArray(arr []LoreStorageGetFileResolvedItem) (LoreStorageGetFileResolvedItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageGetFileResolvedItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageGetFileResolvedItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageGetFileResolvedItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageGetFileResolvedItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreStorageUploadItemArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreStorageUploadItemArray = []LoreStorageUploadItem

func (arr LoreStorageUploadItemArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreStorageUploadItemArrayFFI) Get(index int) LoreStorageUploadItem {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreStorageUploadItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreStorageUploadItemArrayFFI) Clone() []LoreStorageUploadItem {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreStorageUploadItemFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreStorageUploadItem, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreStorageUploadItemArray(arr []LoreStorageUploadItem) (LoreStorageUploadItemArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreStorageUploadItemArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreStorageUploadItemFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreStorageUploadItem(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreStorageUploadItemArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeAddEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeAddEntryArray = []LoreRevisionTreeAddEntry

func (arr LoreRevisionTreeAddEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeAddEntryArrayFFI) Get(index int) LoreRevisionTreeAddEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeAddEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeAddEntryArrayFFI) Clone() []LoreRevisionTreeAddEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeAddEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeAddEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeAddEntryArray(arr []LoreRevisionTreeAddEntry) (LoreRevisionTreeAddEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeAddEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeAddEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeAddEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeAddEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeDeleteEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeDeleteEntryArray = []LoreRevisionTreeDeleteEntry

func (arr LoreRevisionTreeDeleteEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeDeleteEntryArrayFFI) Get(index int) LoreRevisionTreeDeleteEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeDeleteEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeDeleteEntryArrayFFI) Clone() []LoreRevisionTreeDeleteEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeDeleteEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeDeleteEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeDeleteEntryArray(arr []LoreRevisionTreeDeleteEntry) (LoreRevisionTreeDeleteEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeDeleteEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeDeleteEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeDeleteEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeDeleteEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeModifyEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeModifyEntryArray = []LoreRevisionTreeModifyEntry

func (arr LoreRevisionTreeModifyEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeModifyEntryArrayFFI) Get(index int) LoreRevisionTreeModifyEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeModifyEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeModifyEntryArrayFFI) Clone() []LoreRevisionTreeModifyEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeModifyEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeModifyEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeModifyEntryArray(arr []LoreRevisionTreeModifyEntry) (LoreRevisionTreeModifyEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeModifyEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeModifyEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeModifyEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeModifyEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeMoveEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeMoveEntryArray = []LoreRevisionTreeMoveEntry

func (arr LoreRevisionTreeMoveEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeMoveEntryArrayFFI) Get(index int) LoreRevisionTreeMoveEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeMoveEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeMoveEntryArrayFFI) Clone() []LoreRevisionTreeMoveEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeMoveEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeMoveEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeMoveEntryArray(arr []LoreRevisionTreeMoveEntry) (LoreRevisionTreeMoveEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeMoveEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeMoveEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeMoveEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeMoveEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeMetadataSetEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeMetadataSetEntryArray = []LoreRevisionTreeMetadataSetEntry

func (arr LoreRevisionTreeMetadataSetEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeMetadataSetEntryArrayFFI) Get(index int) LoreRevisionTreeMetadataSetEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeMetadataSetEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeMetadataSetEntryArrayFFI) Clone() []LoreRevisionTreeMetadataSetEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeMetadataSetEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeMetadataSetEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeMetadataSetEntryArray(arr []LoreRevisionTreeMetadataSetEntry) (LoreRevisionTreeMetadataSetEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeMetadataSetEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeMetadataSetEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeMetadataSetEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeMetadataSetEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeMetadataGetEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeMetadataGetEntryArray = []LoreRevisionTreeMetadataGetEntry

func (arr LoreRevisionTreeMetadataGetEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeMetadataGetEntryArrayFFI) Get(index int) LoreRevisionTreeMetadataGetEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeMetadataGetEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeMetadataGetEntryArrayFFI) Clone() []LoreRevisionTreeMetadataGetEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeMetadataGetEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeMetadataGetEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeMetadataGetEntryArray(arr []LoreRevisionTreeMetadataGetEntry) (LoreRevisionTreeMetadataGetEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeMetadataGetEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeMetadataGetEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeMetadataGetEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeMetadataGetEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionTreeMetadataClearEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionTreeMetadataClearEntryArray = []LoreRevisionTreeMetadataClearEntry

func (arr LoreRevisionTreeMetadataClearEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionTreeMetadataClearEntryArrayFFI) Get(index int) LoreRevisionTreeMetadataClearEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionTreeMetadataClearEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionTreeMetadataClearEntryArrayFFI) Clone() []LoreRevisionTreeMetadataClearEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionTreeMetadataClearEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionTreeMetadataClearEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionTreeMetadataClearEntryArray(arr []LoreRevisionTreeMetadataClearEntry) (LoreRevisionTreeMetadataClearEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionTreeMetadataClearEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionTreeMetadataClearEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionTreeMetadataClearEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionTreeMetadataClearEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreRevisionGraphBranchMetadataEntryArrayFFI struct {
	Ptr   uintptr
	Count uint64
}

type LoreRevisionGraphBranchMetadataEntryArray = []LoreRevisionGraphBranchMetadataEntry

func (arr LoreRevisionGraphBranchMetadataEntryArrayFFI) Len() int {
	return int(arr.Count)
}

func (arr LoreRevisionGraphBranchMetadataEntryArrayFFI) Get(index int) LoreRevisionGraphBranchMetadataEntry {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreRevisionGraphBranchMetadataEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].Clone()
}

func (arr LoreRevisionGraphBranchMetadataEntryArrayFFI) Clone() []LoreRevisionGraphBranchMetadataEntry {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	// The native elements are FFI-layout structs whose strings and arrays point
	// into memory the library frees after the call; deep-copy each one.
	cDataSlice := unsafe.Slice((*LoreRevisionGraphBranchMetadataEntryFFI)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]LoreRevisionGraphBranchMetadataEntry, arr.Count)
	for i := range cDataSlice {
		result[i] = cDataSlice[i].Clone()
	}
	return result
}

func NewLoreRevisionGraphBranchMetadataEntryArray(arr []LoreRevisionGraphBranchMetadataEntry) (LoreRevisionGraphBranchMetadataEntryArrayFFI, func()) {
	if len(arr) == 0 {
		return LoreRevisionGraphBranchMetadataEntryArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Element type has separate Go and FFI representations; convert each item
	// through its NewXxx() builder so the FFI buffer contains FFI-layout structs.
	ffiArray := make([]LoreRevisionGraphBranchMetadataEntryFFI, len(arr))
	cleanups := make([]func(), len(arr))
	for i := range arr {
		ffiArray[i], cleanups[i] = NewLoreRevisionGraphBranchMetadataEntry(arr[i])
	}

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&ffiArray[0])
	arrayPtr := uintptr(unsafe.Pointer(&ffiArray[0]))

	cleanup := func() {
		for _, c := range cleanups {
			c()
		}
		pinner.Unpin()
	}

	return LoreRevisionGraphBranchMetadataEntryArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(arr)),
	}, cleanup
}

type LoreTraceLocationFFI struct {
	/* The source file path. */
	File LoreString
	/* The line number in the source file. */
	Line uint32
	/* The column number in the source file. */
	Column uint32
	/* The context describing the operation at this location, or an empty
	string when the location has none. */
	Context LoreString
}

type LoreTraceLocation struct {
	/* The source file path. */
	File string
	/* The line number in the source file. */
	Line uint32
	/* The column number in the source file. */
	Column uint32
	/* The context describing the operation at this location, or an empty
	string when the location has none. */
	Context string
}

func NewLoreTraceLocation(opts LoreTraceLocation) (LoreTraceLocationFFI, func()) {
	valFile, cleanupFile := NewLoreString(opts.File)
	valContext, cleanupContext := NewLoreString(opts.Context)

	cleanup := func() {
		cleanupFile()
		cleanupContext()
	}

	return LoreTraceLocationFFI{
		File:    valFile,
		Line:    opts.Line,
		Column:  opts.Column,
		Context: valContext,
	}, cleanup
}

func (e *LoreTraceLocationFFI) Clone() LoreTraceLocation {
	return LoreTraceLocation{
		File:    e.File.Clone(),
		Line:    e.Line,
		Column:  e.Column,
		Context: e.Context.Clone(),
	}
}

type LoreErrorDetailFFI struct {
	/* The error's code, a `lore_error_code_t` value: `0` on success, `-1` for an internal
	error. */
	ErrorCode int32
	/* The error message, taken from the error's `Display` output. Empty on
	success. */
	Message LoreString
	/* The captured trace, one location per trace entry. Empty when
	`track-locations` is off or the error carries no trace. */
	TraceLocations LoreTraceLocationArrayFFI
}

type LoreErrorDetail struct {
	/* The error's code, a `lore_error_code_t` value: `0` on success, `-1` for an internal
	error. */
	ErrorCode int32
	/* The error message, taken from the error's `Display` output. Empty on
	success. */
	Message string
	/* The captured trace, one location per trace entry. Empty when
	`track-locations` is off or the error carries no trace. */
	TraceLocations LoreTraceLocationArray
}

func NewLoreErrorDetail(opts LoreErrorDetail) (LoreErrorDetailFFI, func()) {
	valMessage, cleanupMessage := NewLoreString(opts.Message)
	valTraceLocations, cleanupTraceLocations := NewLoreTraceLocationArray(opts.TraceLocations)

	cleanup := func() {
		cleanupMessage()
		cleanupTraceLocations()
	}

	return LoreErrorDetailFFI{
		ErrorCode:      opts.ErrorCode,
		Message:        valMessage,
		TraceLocations: valTraceLocations,
	}, cleanup
}

func (e *LoreErrorDetailFFI) Clone() LoreErrorDetail {
	return LoreErrorDetail{
		ErrorCode:      e.ErrorCode,
		Message:        e.Message.Clone(),
		TraceLocations: e.TraceLocations.Clone(),
	}
}

type LoreBranchPointFFI struct {
	/* The branch. */
	Branch LoreBranchId
	/* The revision on the branch. */
	Revision LoreHash
}

type LoreBranchPoint struct {
	/* The branch. */
	Branch LoreBranchId
	/* The revision on the branch. */
	Revision LoreHash
}

func NewLoreBranchPoint(opts LoreBranchPoint) (LoreBranchPointFFI, func()) {

	cleanup := func() {
	}

	return LoreBranchPointFFI{
		Branch:   opts.Branch,
		Revision: opts.Revision,
	}, cleanup
}

func (e *LoreBranchPointFFI) Clone() LoreBranchPoint {
	return LoreBranchPoint{
		Branch:   e.Branch,
		Revision: e.Revision,
	}
}

type LoreBranchDiffNodeDataFFI struct {
	/* File action applied to the node. */
	Action LoreFileAction
	/* Path of the node. */
	Path LoreString
	/* Set when the change was merged automatically. */
	Automerged uint8
	/* Previous path of the node when it was moved or copied. Empty otherwise. */
	FromPath LoreString
}

type LoreBranchDiffNodeData struct {
	/* File action applied to the node. */
	Action LoreFileAction
	/* Path of the node. */
	Path string
	/* Set when the change was merged automatically. */
	Automerged bool
	/* Previous path of the node when it was moved or copied. Empty otherwise. */
	FromPath string
}

func NewLoreBranchDiffNodeData(opts LoreBranchDiffNodeData) (LoreBranchDiffNodeDataFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valAutomerged, cleanupAutomerged := Newuint8(opts.Automerged)
	valFromPath, cleanupFromPath := NewLoreString(opts.FromPath)

	cleanup := func() {
		cleanupPath()
		cleanupAutomerged()
		cleanupFromPath()
	}

	return LoreBranchDiffNodeDataFFI{
		Action:     opts.Action,
		Path:       valPath,
		Automerged: valAutomerged,
		FromPath:   valFromPath,
	}, cleanup
}

func (e *LoreBranchDiffNodeDataFFI) Clone() LoreBranchDiffNodeData {
	return LoreBranchDiffNodeData{
		Action:     e.Action,
		Path:       e.Path.Clone(),
		Automerged: e.Automerged != 0,
		FromPath:   e.FromPath.Clone(),
	}
}

type LoreBranchSwitchDataFFI struct {
	/* Branch identifier. */
	Id LoreBranchId
	/* Branch name. */
	Name LoreString
	/* Latest revision known locally for the branch. */
	LatestLocal LoreHash
	/* Latest revision known on the remote for the branch. */
	LatestRemote LoreHash
	/* Revision the branch is switched to. */
	Revision LoreHash
	/* Where the branch exists: local, remote, or both. */
	Location LoreBranchLocation
}

type LoreBranchSwitchData struct {
	/* Branch identifier. */
	Id LoreBranchId
	/* Branch name. */
	Name string
	/* Latest revision known locally for the branch. */
	LatestLocal LoreHash
	/* Latest revision known on the remote for the branch. */
	LatestRemote LoreHash
	/* Revision the branch is switched to. */
	Revision LoreHash
	/* Where the branch exists: local, remote, or both. */
	Location LoreBranchLocation
}

func NewLoreBranchSwitchData(opts LoreBranchSwitchData) (LoreBranchSwitchDataFFI, func()) {
	valName, cleanupName := NewLoreString(opts.Name)

	cleanup := func() {
		cleanupName()
	}

	return LoreBranchSwitchDataFFI{
		Id:           opts.Id,
		Name:         valName,
		LatestLocal:  opts.LatestLocal,
		LatestRemote: opts.LatestRemote,
		Revision:     opts.Revision,
		Location:     opts.Location,
	}, cleanup
}

func (e *LoreBranchSwitchDataFFI) Clone() LoreBranchSwitchData {
	return LoreBranchSwitchData{
		Id:           e.Id,
		Name:         e.Name.Clone(),
		LatestLocal:  e.LatestLocal,
		LatestRemote: e.LatestRemote,
		Revision:     e.Revision,
		Location:     e.Location,
	}
}

type LoreFileResetCountDataFFI struct {
	/* Number of directories that were reset. */
	DirectoryResetCount uint64
	/* Number of directories that were deleted. */
	DirectoryDeleteCount uint64
	/* Number of files that were reset. */
	FileResetCount uint64
	/* Number of files that were deleted. */
	FileDeleteCount uint64
}

type LoreFileResetCountData struct {
	/* Number of directories that were reset. */
	DirectoryResetCount uint64
	/* Number of directories that were deleted. */
	DirectoryDeleteCount uint64
	/* Number of files that were reset. */
	FileResetCount uint64
	/* Number of files that were deleted. */
	FileDeleteCount uint64
}

func NewLoreFileResetCountData(opts LoreFileResetCountData) (LoreFileResetCountDataFFI, func()) {

	cleanup := func() {
	}

	return LoreFileResetCountDataFFI{
		DirectoryResetCount:  opts.DirectoryResetCount,
		DirectoryDeleteCount: opts.DirectoryDeleteCount,
		FileResetCount:       opts.FileResetCount,
		FileDeleteCount:      opts.FileDeleteCount,
	}, cleanup
}

func (e *LoreFileResetCountDataFFI) Clone() LoreFileResetCountData {
	return LoreFileResetCountData{
		DirectoryResetCount:  e.DirectoryResetCount,
		DirectoryDeleteCount: e.DirectoryDeleteCount,
		FileResetCount:       e.FileResetCount,
		FileDeleteCount:      e.FileDeleteCount,
	}
}

type LoreFileStageCountDataFFI struct {
	/* Number of directories staged as modified. */
	DirectoryModifyCount uint64
	/* Number of directories staged as added. */
	DirectoryAddCount uint64
	/* Number of directories staged as deleted. */
	DirectoryDeleteCount uint64
	/* Number of directories staged as moved. */
	DirectoryMoveCount uint64
	/* Number of files staged as modified. */
	FileModifyCount uint64
	/* Number of files staged as added. */
	FileAddCount uint64
	/* Number of files staged as deleted. */
	FileDeleteCount uint64
	/* Number of files staged as moved. */
	FileMoveCount uint64
	/* Total number of items processed. */
	TotalCount uint64
}

type LoreFileStageCountData struct {
	/* Number of directories staged as modified. */
	DirectoryModifyCount uint64
	/* Number of directories staged as added. */
	DirectoryAddCount uint64
	/* Number of directories staged as deleted. */
	DirectoryDeleteCount uint64
	/* Number of directories staged as moved. */
	DirectoryMoveCount uint64
	/* Number of files staged as modified. */
	FileModifyCount uint64
	/* Number of files staged as added. */
	FileAddCount uint64
	/* Number of files staged as deleted. */
	FileDeleteCount uint64
	/* Number of files staged as moved. */
	FileMoveCount uint64
	/* Total number of items processed. */
	TotalCount uint64
}

func NewLoreFileStageCountData(opts LoreFileStageCountData) (LoreFileStageCountDataFFI, func()) {

	cleanup := func() {
	}

	return LoreFileStageCountDataFFI{
		DirectoryModifyCount: opts.DirectoryModifyCount,
		DirectoryAddCount:    opts.DirectoryAddCount,
		DirectoryDeleteCount: opts.DirectoryDeleteCount,
		DirectoryMoveCount:   opts.DirectoryMoveCount,
		FileModifyCount:      opts.FileModifyCount,
		FileAddCount:         opts.FileAddCount,
		FileDeleteCount:      opts.FileDeleteCount,
		FileMoveCount:        opts.FileMoveCount,
		TotalCount:           opts.TotalCount,
	}, cleanup
}

func (e *LoreFileStageCountDataFFI) Clone() LoreFileStageCountData {
	return LoreFileStageCountData{
		DirectoryModifyCount: e.DirectoryModifyCount,
		DirectoryAddCount:    e.DirectoryAddCount,
		DirectoryDeleteCount: e.DirectoryDeleteCount,
		DirectoryMoveCount:   e.DirectoryMoveCount,
		FileModifyCount:      e.FileModifyCount,
		FileAddCount:         e.FileAddCount,
		FileDeleteCount:      e.FileDeleteCount,
		FileMoveCount:        e.FileMoveCount,
		TotalCount:           e.TotalCount,
	}
}

type LoreFileUnstageCountDataFFI struct {
	/* Number of directories and links that were unstaged. */
	DirectoryUnstagedCount uint64
	/* Number of directories that were discarded. */
	DirectoryDiscardedCount uint64
	/* Number of files that were unstaged. */
	FileUnstagedCount uint64
	/* Number of files that were discarded. */
	FileDiscardedCount uint64
	/* Total number of items processed. */
	TotalCount uint64
}

type LoreFileUnstageCountData struct {
	/* Number of directories and links that were unstaged. */
	DirectoryUnstagedCount uint64
	/* Number of directories that were discarded. */
	DirectoryDiscardedCount uint64
	/* Number of files that were unstaged. */
	FileUnstagedCount uint64
	/* Number of files that were discarded. */
	FileDiscardedCount uint64
	/* Total number of items processed. */
	TotalCount uint64
}

func NewLoreFileUnstageCountData(opts LoreFileUnstageCountData) (LoreFileUnstageCountDataFFI, func()) {

	cleanup := func() {
	}

	return LoreFileUnstageCountDataFFI{
		DirectoryUnstagedCount:  opts.DirectoryUnstagedCount,
		DirectoryDiscardedCount: opts.DirectoryDiscardedCount,
		FileUnstagedCount:       opts.FileUnstagedCount,
		FileDiscardedCount:      opts.FileDiscardedCount,
		TotalCount:              opts.TotalCount,
	}, cleanup
}

func (e *LoreFileUnstageCountDataFFI) Clone() LoreFileUnstageCountData {
	return LoreFileUnstageCountData{
		DirectoryUnstagedCount:  e.DirectoryUnstagedCount,
		DirectoryDiscardedCount: e.DirectoryDiscardedCount,
		FileUnstagedCount:       e.FileUnstagedCount,
		FileDiscardedCount:      e.FileDiscardedCount,
		TotalCount:              e.TotalCount,
	}
}

type LoreFragmentFFI struct {
	/* Flags */
	Flags uint32
	/* Payload size */
	SizePayload uint32
	/* Size of the uncompressed and reassembled content */
	SizeContent uint64
}

type LoreFragment struct {
	/* Flags */
	Flags uint32
	/* Payload size */
	SizePayload uint32
	/* Size of the uncompressed and reassembled content */
	SizeContent uint64
}

func NewLoreFragment(opts LoreFragment) (LoreFragmentFFI, func()) {

	cleanup := func() {
	}

	return LoreFragmentFFI{
		Flags:       opts.Flags,
		SizePayload: opts.SizePayload,
		SizeContent: opts.SizeContent,
	}, cleanup
}

func (e *LoreFragmentFFI) Clone() LoreFragment {
	return LoreFragment{
		Flags:       e.Flags,
		SizePayload: e.SizePayload,
		SizeContent: e.SizeContent,
	}
}

type LoreRepositoryCloneCountDataFFI struct {
	/* Number of files finished. */
	FileComplete uint64
	/* Number of files kept as they already matched. */
	FileRetain uint64
	/* Number of files replaced. */
	FileReplace uint64
	/* Total number of files discovered to process. */
	FileCount uint64
	/* Number of files currently being processed. */
	FileInflight uint64
	/* Number of fragment fetches currently in flight. */
	FragmentInflight uint64
	/* Number of bytes transferred so far. */
	BytesTransferred uint64
	/* Total number of bytes to transfer. */
	BytesTotal uint64
	/* Non-zero once file discovery has finished. */
	DiscoveryComplete uint8
}

type LoreRepositoryCloneCountData struct {
	/* Number of files finished. */
	FileComplete uint64
	/* Number of files kept as they already matched. */
	FileRetain uint64
	/* Number of files replaced. */
	FileReplace uint64
	/* Total number of files discovered to process. */
	FileCount uint64
	/* Number of files currently being processed. */
	FileInflight uint64
	/* Number of fragment fetches currently in flight. */
	FragmentInflight uint64
	/* Number of bytes transferred so far. */
	BytesTransferred uint64
	/* Total number of bytes to transfer. */
	BytesTotal uint64
	/* Non-zero once file discovery has finished. */
	DiscoveryComplete bool
}

func NewLoreRepositoryCloneCountData(opts LoreRepositoryCloneCountData) (LoreRepositoryCloneCountDataFFI, func()) {
	valDiscoveryComplete, cleanupDiscoveryComplete := Newuint8(opts.DiscoveryComplete)

	cleanup := func() {
		cleanupDiscoveryComplete()
	}

	return LoreRepositoryCloneCountDataFFI{
		FileComplete:      opts.FileComplete,
		FileRetain:        opts.FileRetain,
		FileReplace:       opts.FileReplace,
		FileCount:         opts.FileCount,
		FileInflight:      opts.FileInflight,
		FragmentInflight:  opts.FragmentInflight,
		BytesTransferred:  opts.BytesTransferred,
		BytesTotal:        opts.BytesTotal,
		DiscoveryComplete: valDiscoveryComplete,
	}, cleanup
}

func (e *LoreRepositoryCloneCountDataFFI) Clone() LoreRepositoryCloneCountData {
	return LoreRepositoryCloneCountData{
		FileComplete:      e.FileComplete,
		FileRetain:        e.FileRetain,
		FileReplace:       e.FileReplace,
		FileCount:         e.FileCount,
		FileInflight:      e.FileInflight,
		FragmentInflight:  e.FragmentInflight,
		BytesTransferred:  e.BytesTransferred,
		BytesTotal:        e.BytesTotal,
		DiscoveryComplete: e.DiscoveryComplete != 0,
	}
}

type LoreRevisionCommitCountDataFFI struct {
	/* Number of directories processed so far. */
	DirectoryCount uint64
	/* Total number of directories to process. */
	DirectoryTotal uint64
	/* Number of files processed so far. */
	FileCount uint64
	/* Total number of files to process. */
	FileTotal uint64
	/* Number of directories deleted. */
	DirectoryDeleteCount uint64
	/* Number of files modified. */
	FileModifyCount uint64
	/* Number of files deleted. */
	FileDeleteCount uint64
	/* Number of content bytes transferred so far. */
	BytesTransferred uint64
	/* Total number of content bytes to transfer. */
	BytesTotal uint64
	/* Set when file and directory discovery has finished. */
	DiscoveryComplete uint8
}

type LoreRevisionCommitCountData struct {
	/* Number of directories processed so far. */
	DirectoryCount uint64
	/* Total number of directories to process. */
	DirectoryTotal uint64
	/* Number of files processed so far. */
	FileCount uint64
	/* Total number of files to process. */
	FileTotal uint64
	/* Number of directories deleted. */
	DirectoryDeleteCount uint64
	/* Number of files modified. */
	FileModifyCount uint64
	/* Number of files deleted. */
	FileDeleteCount uint64
	/* Number of content bytes transferred so far. */
	BytesTransferred uint64
	/* Total number of content bytes to transfer. */
	BytesTotal uint64
	/* Set when file and directory discovery has finished. */
	DiscoveryComplete bool
}

func NewLoreRevisionCommitCountData(opts LoreRevisionCommitCountData) (LoreRevisionCommitCountDataFFI, func()) {
	valDiscoveryComplete, cleanupDiscoveryComplete := Newuint8(opts.DiscoveryComplete)

	cleanup := func() {
		cleanupDiscoveryComplete()
	}

	return LoreRevisionCommitCountDataFFI{
		DirectoryCount:       opts.DirectoryCount,
		DirectoryTotal:       opts.DirectoryTotal,
		FileCount:            opts.FileCount,
		FileTotal:            opts.FileTotal,
		DirectoryDeleteCount: opts.DirectoryDeleteCount,
		FileModifyCount:      opts.FileModifyCount,
		FileDeleteCount:      opts.FileDeleteCount,
		BytesTransferred:     opts.BytesTransferred,
		BytesTotal:           opts.BytesTotal,
		DiscoveryComplete:    valDiscoveryComplete,
	}, cleanup
}

func (e *LoreRevisionCommitCountDataFFI) Clone() LoreRevisionCommitCountData {
	return LoreRevisionCommitCountData{
		DirectoryCount:       e.DirectoryCount,
		DirectoryTotal:       e.DirectoryTotal,
		FileCount:            e.FileCount,
		FileTotal:            e.FileTotal,
		DirectoryDeleteCount: e.DirectoryDeleteCount,
		FileModifyCount:      e.FileModifyCount,
		FileDeleteCount:      e.FileDeleteCount,
		BytesTransferred:     e.BytesTransferred,
		BytesTotal:           e.BytesTotal,
		DiscoveryComplete:    e.DiscoveryComplete != 0,
	}
}

type LoreSharedStoreListItemFFI struct {
	/* Remote URL the shared store is for. */
	RemoteUrl LoreString
	/* Path to the shared store on disk. */
	StorePath LoreString
	/* Paths to instances using the shared store, empty for a store listed without its instances. */
	InstancePaths LoreStringArrayFFI
	/* Ids of instances using the shared store, empty for a store listed without its instances. */
	InstanceIds LoreInstanceIdArrayFFI
}

type LoreSharedStoreListItem struct {
	/* Remote URL the shared store is for. */
	RemoteUrl string
	/* Path to the shared store on disk. */
	StorePath string
	/* Paths to instances using the shared store, empty for a store listed without its instances. */
	InstancePaths []string
	/* Ids of instances using the shared store, empty for a store listed without its instances. */
	InstanceIds LoreInstanceIdArray
}

func NewLoreSharedStoreListItem(opts LoreSharedStoreListItem) (LoreSharedStoreListItemFFI, func()) {
	valRemoteUrl, cleanupRemoteUrl := NewLoreString(opts.RemoteUrl)
	valStorePath, cleanupStorePath := NewLoreString(opts.StorePath)
	valInstancePaths, cleanupInstancePaths := NewLoreStringArray(opts.InstancePaths)
	valInstanceIds, cleanupInstanceIds := NewLoreInstanceIdArray(opts.InstanceIds)

	cleanup := func() {
		cleanupRemoteUrl()
		cleanupStorePath()
		cleanupInstancePaths()
		cleanupInstanceIds()
	}

	return LoreSharedStoreListItemFFI{
		RemoteUrl:     valRemoteUrl,
		StorePath:     valStorePath,
		InstancePaths: valInstancePaths,
		InstanceIds:   valInstanceIds,
	}, cleanup
}

func (e *LoreSharedStoreListItemFFI) Clone() LoreSharedStoreListItem {
	return LoreSharedStoreListItem{
		RemoteUrl:     e.RemoteUrl.Clone(),
		StorePath:     e.StorePath.Clone(),
		InstancePaths: e.InstancePaths.Clone(),
		InstanceIds:   e.InstanceIds.Clone(),
	}
}

type LoreCommitFileStatsDataFFI struct {
	/* Files staged as new additions. */
	Added uint64
	/* Files whose content or mode changed. */
	Modified uint64
	/* Files staged for deletion. */
	Deleted uint64
	/* Files staged as moves. */
	Moved uint64
	/* Files staged as copies. */
	Copied uint64
	/* Directories staged for deletion. */
	DirectoriesDeleted uint64
	/* Files the commit read off disk and fragmented. A different set from
	`files`: a staged file whose content turns out to match the revision it is
	committed against is read and committed as nothing, a view-excluded path is
	committed from its staged node without being read, and an in-memory commit
	reads none at all. */
	FilesRead uint64
	/* Uncompressed content bytes of `files_read`. The same number the progress
	event reports as `bytesTransferred`. */
	BytesTransferred uint64
	/* Files whose content the commit wrote: `added + modified + moved + copied`. */
	Files uint64
	/* Uncompressed content size of exactly the `files` above, so the two are a
	pair. A delete contributes none.

	Distinct from [`FragmentWriteCounts::data_content_bytes`], which counts
	fragments rather than files and excludes every fragment that needed no
	payload. */
	FileBytes uint64
}

type LoreCommitFileStatsData struct {
	/* Files staged as new additions. */
	Added uint64
	/* Files whose content or mode changed. */
	Modified uint64
	/* Files staged for deletion. */
	Deleted uint64
	/* Files staged as moves. */
	Moved uint64
	/* Files staged as copies. */
	Copied uint64
	/* Directories staged for deletion. */
	DirectoriesDeleted uint64
	/* Files the commit read off disk and fragmented. A different set from
	`files`: a staged file whose content turns out to match the revision it is
	committed against is read and committed as nothing, a view-excluded path is
	committed from its staged node without being read, and an in-memory commit
	reads none at all. */
	FilesRead uint64
	/* Uncompressed content bytes of `files_read`. The same number the progress
	event reports as `bytesTransferred`. */
	BytesTransferred uint64
	/* Files whose content the commit wrote: `added + modified + moved + copied`. */
	Files uint64
	/* Uncompressed content size of exactly the `files` above, so the two are a
	pair. A delete contributes none.

	Distinct from [`FragmentWriteCounts::data_content_bytes`], which counts
	fragments rather than files and excludes every fragment that needed no
	payload. */
	FileBytes uint64
}

func NewLoreCommitFileStatsData(opts LoreCommitFileStatsData) (LoreCommitFileStatsDataFFI, func()) {

	cleanup := func() {
	}

	return LoreCommitFileStatsDataFFI{
		Added:              opts.Added,
		Modified:           opts.Modified,
		Deleted:            opts.Deleted,
		Moved:              opts.Moved,
		Copied:             opts.Copied,
		DirectoriesDeleted: opts.DirectoriesDeleted,
		FilesRead:          opts.FilesRead,
		BytesTransferred:   opts.BytesTransferred,
		Files:              opts.Files,
		FileBytes:          opts.FileBytes,
	}, cleanup
}

func (e *LoreCommitFileStatsDataFFI) Clone() LoreCommitFileStatsData {
	return LoreCommitFileStatsData{
		Added:              e.Added,
		Modified:           e.Modified,
		Deleted:            e.Deleted,
		Moved:              e.Moved,
		Copied:             e.Copied,
		DirectoriesDeleted: e.DirectoriesDeleted,
		FilesRead:          e.FilesRead,
		BytesTransferred:   e.BytesTransferred,
		Files:              e.Files,
		FileBytes:          e.FileBytes,
	}
}

type LoreFragmentStatsDataFFI struct {
	/* Fragments handed to the store, whatever came of them. */
	FragmentsProduced uint64
	/* Uncompressed content bytes the produced fragments stand for. */
	FragmentContentBytes uint64
	/* Fragments the stores already held in the form the write wanted, so no
	payload was loaded, compressed or uploaded for them. */
	FragmentsDeduplicated uint64
	/* Content bytes of `fragments_deduplicated`. */
	DeduplicatedContentBytes uint64
	/* Fragments that entered the write pipeline. */
	FragmentsProcessed uint64
	/* Content bytes of `fragments_processed`. */
	ProcessedContentBytes uint64
	/* Of `fragments_processed`, those that produced a stored payload of content. */
	DataFragments uint64
	/* Stored payload bytes of `data_fragments`, after compression where the
	pipeline compressed them. */
	DataPayloadBytes uint64
	/* Uncompressed content bytes `data_fragments` stand for. Compare against
	`data_payload_bytes` for the compression ratio. */
	DataContentBytes uint64
	/* Of `fragments_processed`, those that produced a stored fragment list. */
	Fragmentlists uint64
	/* Stored payload bytes of `fragmentlists`. */
	FragmentlistPayloadBytes uint64
	/* Of `fragments_processed`, those that needed no payload, so none was
	prepared: the remote duplicated an association for them or already held
	them, and the write did not ask for the payload to be cached locally. */
	NoPayloadFragments uint64
	/* Content bytes `no_payload_fragments` stand for. */
	NoPayloadContentBytes uint64
	/* Terminal entries written to the local store. */
	LocalWrites uint64
	/* Of `local_writes`, those that recorded only the fragment header — the
	payload lives on the remote and was not cached here. */
	LocalMetadataWrites uint64
	/* Of `local_writes`, those that also wrote a payload. */
	LocalPayloadWrites uint64
	/* Payload bytes written by `local_payload_writes`. */
	LocalPayloadBytes uint64
	/* Fragments registered with the remote. */
	RemoteWrites uint64
	/* Of `remote_writes`, those the remote duplicated from an association it
	already held, so no payload crossed the wire. */
	RemoteCopyWrites uint64
	/* Of `remote_writes`, those whose payload was uploaded. */
	RemotePutWrites uint64
	/* Payload bytes uploaded by `remote_put_writes`. */
	RemotePutBytes uint64
	/* Fragments the remote already held under this very address, so they took
	neither a copy nor an upload. */
	RemoteAlreadyDurable uint64
	/* Fragments written with no remote consulted, a local-only write having been
	asked for. Branch latest history is one such write, which the server does
	not store, so a commit against a remote has exactly one. */
	LocalOnlyWrites uint64
	/* Fragments stored only locally for a later push to offer again. Either the
	upload failed or the peer throttled the copy and no upload was attempted.
	Their payloads also count toward `local_payload_writes`, which does not
	distinguish them from payloads kept locally by request. */
	RemoteUploadFailed uint64
	/* Of `fragments_processed`, those the remote was asked about before their
	payload was prepared, the write having asked for that (`remote_query`). */
	RemoteQueries uint64
	/* Of `remote_queries`, those the remote already held under this very
	address, so no payload was sent for them. They count toward
	`remote_already_durable` too. */
	RemoteQueryHits uint64
	/* Payload bytes the remote holds for `remote_query_hits`, which the write
	did not send. */
	RemoteQueryUnsentBytes uint64
}

type LoreFragmentStatsData struct {
	/* Fragments handed to the store, whatever came of them. */
	FragmentsProduced uint64
	/* Uncompressed content bytes the produced fragments stand for. */
	FragmentContentBytes uint64
	/* Fragments the stores already held in the form the write wanted, so no
	payload was loaded, compressed or uploaded for them. */
	FragmentsDeduplicated uint64
	/* Content bytes of `fragments_deduplicated`. */
	DeduplicatedContentBytes uint64
	/* Fragments that entered the write pipeline. */
	FragmentsProcessed uint64
	/* Content bytes of `fragments_processed`. */
	ProcessedContentBytes uint64
	/* Of `fragments_processed`, those that produced a stored payload of content. */
	DataFragments uint64
	/* Stored payload bytes of `data_fragments`, after compression where the
	pipeline compressed them. */
	DataPayloadBytes uint64
	/* Uncompressed content bytes `data_fragments` stand for. Compare against
	`data_payload_bytes` for the compression ratio. */
	DataContentBytes uint64
	/* Of `fragments_processed`, those that produced a stored fragment list. */
	Fragmentlists uint64
	/* Stored payload bytes of `fragmentlists`. */
	FragmentlistPayloadBytes uint64
	/* Of `fragments_processed`, those that needed no payload, so none was
	prepared: the remote duplicated an association for them or already held
	them, and the write did not ask for the payload to be cached locally. */
	NoPayloadFragments uint64
	/* Content bytes `no_payload_fragments` stand for. */
	NoPayloadContentBytes uint64
	/* Terminal entries written to the local store. */
	LocalWrites uint64
	/* Of `local_writes`, those that recorded only the fragment header — the
	payload lives on the remote and was not cached here. */
	LocalMetadataWrites uint64
	/* Of `local_writes`, those that also wrote a payload. */
	LocalPayloadWrites uint64
	/* Payload bytes written by `local_payload_writes`. */
	LocalPayloadBytes uint64
	/* Fragments registered with the remote. */
	RemoteWrites uint64
	/* Of `remote_writes`, those the remote duplicated from an association it
	already held, so no payload crossed the wire. */
	RemoteCopyWrites uint64
	/* Of `remote_writes`, those whose payload was uploaded. */
	RemotePutWrites uint64
	/* Payload bytes uploaded by `remote_put_writes`. */
	RemotePutBytes uint64
	/* Fragments the remote already held under this very address, so they took
	neither a copy nor an upload. */
	RemoteAlreadyDurable uint64
	/* Fragments written with no remote consulted, a local-only write having been
	asked for. Branch latest history is one such write, which the server does
	not store, so a commit against a remote has exactly one. */
	LocalOnlyWrites uint64
	/* Fragments stored only locally for a later push to offer again. Either the
	upload failed or the peer throttled the copy and no upload was attempted.
	Their payloads also count toward `local_payload_writes`, which does not
	distinguish them from payloads kept locally by request. */
	RemoteUploadFailed uint64
	/* Of `fragments_processed`, those the remote was asked about before their
	payload was prepared, the write having asked for that (`remote_query`). */
	RemoteQueries uint64
	/* Of `remote_queries`, those the remote already held under this very
	address, so no payload was sent for them. They count toward
	`remote_already_durable` too. */
	RemoteQueryHits uint64
	/* Payload bytes the remote holds for `remote_query_hits`, which the write
	did not send. */
	RemoteQueryUnsentBytes uint64
}

func NewLoreFragmentStatsData(opts LoreFragmentStatsData) (LoreFragmentStatsDataFFI, func()) {

	cleanup := func() {
	}

	return LoreFragmentStatsDataFFI{
		FragmentsProduced:        opts.FragmentsProduced,
		FragmentContentBytes:     opts.FragmentContentBytes,
		FragmentsDeduplicated:    opts.FragmentsDeduplicated,
		DeduplicatedContentBytes: opts.DeduplicatedContentBytes,
		FragmentsProcessed:       opts.FragmentsProcessed,
		ProcessedContentBytes:    opts.ProcessedContentBytes,
		DataFragments:            opts.DataFragments,
		DataPayloadBytes:         opts.DataPayloadBytes,
		DataContentBytes:         opts.DataContentBytes,
		Fragmentlists:            opts.Fragmentlists,
		FragmentlistPayloadBytes: opts.FragmentlistPayloadBytes,
		NoPayloadFragments:       opts.NoPayloadFragments,
		NoPayloadContentBytes:    opts.NoPayloadContentBytes,
		LocalWrites:              opts.LocalWrites,
		LocalMetadataWrites:      opts.LocalMetadataWrites,
		LocalPayloadWrites:       opts.LocalPayloadWrites,
		LocalPayloadBytes:        opts.LocalPayloadBytes,
		RemoteWrites:             opts.RemoteWrites,
		RemoteCopyWrites:         opts.RemoteCopyWrites,
		RemotePutWrites:          opts.RemotePutWrites,
		RemotePutBytes:           opts.RemotePutBytes,
		RemoteAlreadyDurable:     opts.RemoteAlreadyDurable,
		LocalOnlyWrites:          opts.LocalOnlyWrites,
		RemoteUploadFailed:       opts.RemoteUploadFailed,
		RemoteQueries:            opts.RemoteQueries,
		RemoteQueryHits:          opts.RemoteQueryHits,
		RemoteQueryUnsentBytes:   opts.RemoteQueryUnsentBytes,
	}, cleanup
}

func (e *LoreFragmentStatsDataFFI) Clone() LoreFragmentStatsData {
	return LoreFragmentStatsData{
		FragmentsProduced:        e.FragmentsProduced,
		FragmentContentBytes:     e.FragmentContentBytes,
		FragmentsDeduplicated:    e.FragmentsDeduplicated,
		DeduplicatedContentBytes: e.DeduplicatedContentBytes,
		FragmentsProcessed:       e.FragmentsProcessed,
		ProcessedContentBytes:    e.ProcessedContentBytes,
		DataFragments:            e.DataFragments,
		DataPayloadBytes:         e.DataPayloadBytes,
		DataContentBytes:         e.DataContentBytes,
		Fragmentlists:            e.Fragmentlists,
		FragmentlistPayloadBytes: e.FragmentlistPayloadBytes,
		NoPayloadFragments:       e.NoPayloadFragments,
		NoPayloadContentBytes:    e.NoPayloadContentBytes,
		LocalWrites:              e.LocalWrites,
		LocalMetadataWrites:      e.LocalMetadataWrites,
		LocalPayloadWrites:       e.LocalPayloadWrites,
		LocalPayloadBytes:        e.LocalPayloadBytes,
		RemoteWrites:             e.RemoteWrites,
		RemoteCopyWrites:         e.RemoteCopyWrites,
		RemotePutWrites:          e.RemotePutWrites,
		RemotePutBytes:           e.RemotePutBytes,
		RemoteAlreadyDurable:     e.RemoteAlreadyDurable,
		LocalOnlyWrites:          e.LocalOnlyWrites,
		RemoteUploadFailed:       e.RemoteUploadFailed,
		RemoteQueries:            e.RemoteQueries,
		RemoteQueryHits:          e.RemoteQueryHits,
		RemoteQueryUnsentBytes:   e.RemoteQueryUnsentBytes,
	}
}

type LoreLinkPinSideDataFFI struct {
	/* The branch the row resolves to. */
	Branch LoreBranchId
	/* The revision the row pins. */
	Revision LoreHash
	/* The row's flags: `1` where the link does not follow the parent's branches. */
	Flags uint32
	/* The path in the linked repository the row mounts, empty when it cannot be read. */
	SourcePath LoreString
	/* Message of the revision the row pins, empty when it cannot be read. */
	Message LoreString
}

type LoreLinkPinSideData struct {
	/* The branch the row resolves to. */
	Branch LoreBranchId
	/* The revision the row pins. */
	Revision LoreHash
	/* The row's flags: `1` where the link does not follow the parent's branches. */
	Flags uint32
	/* The path in the linked repository the row mounts, empty when it cannot be read. */
	SourcePath string
	/* Message of the revision the row pins, empty when it cannot be read. */
	Message string
}

func NewLoreLinkPinSideData(opts LoreLinkPinSideData) (LoreLinkPinSideDataFFI, func()) {
	valSourcePath, cleanupSourcePath := NewLoreString(opts.SourcePath)
	valMessage, cleanupMessage := NewLoreString(opts.Message)

	cleanup := func() {
		cleanupSourcePath()
		cleanupMessage()
	}

	return LoreLinkPinSideDataFFI{
		Branch:     opts.Branch,
		Revision:   opts.Revision,
		Flags:      opts.Flags,
		SourcePath: valSourcePath,
		Message:    valMessage,
	}, cleanup
}

func (e *LoreLinkPinSideDataFFI) Clone() LoreLinkPinSideData {
	return LoreLinkPinSideData{
		Branch:     e.Branch,
		Revision:   e.Revision,
		Flags:      e.Flags,
		SourcePath: e.SourcePath.Clone(),
		Message:    e.Message.Clone(),
	}
}

type LoreStorageRemoteConfigFFI struct {
	/* gRPC endpoint of the peer storage service; authenticated with the open call's `globals.identity` */
	RemoteUrl LoreString
}

type LoreStorageRemoteConfig struct {
	/* gRPC endpoint of the peer storage service; authenticated with the open call's `globals.identity` */
	RemoteUrl string
}

func NewLoreStorageRemoteConfig(opts LoreStorageRemoteConfig) (LoreStorageRemoteConfigFFI, func()) {
	valRemoteUrl, cleanupRemoteUrl := NewLoreString(opts.RemoteUrl)

	cleanup := func() {
		cleanupRemoteUrl()
	}

	return LoreStorageRemoteConfigFFI{
		RemoteUrl: valRemoteUrl,
	}, cleanup
}

func (e *LoreStorageRemoteConfigFFI) Clone() LoreStorageRemoteConfig {
	return LoreStorageRemoteConfig{
		RemoteUrl: e.RemoteUrl.Clone(),
	}
}

type LoreStoreFFI struct {
	/* Registry key; `0` is the reserved invalid/unregistered sentinel (zero-init = null handle) */
	HandleId uint64
}

type LoreStore struct {
	/* Registry key; `0` is the reserved invalid/unregistered sentinel (zero-init = null handle) */
	HandleId uint64
}

func NewLoreStore(opts LoreStore) (LoreStoreFFI, func()) {

	cleanup := func() {
	}

	return LoreStoreFFI{
		HandleId: opts.HandleId,
	}, cleanup
}

func (e *LoreStoreFFI) Clone() LoreStore {
	return LoreStore{
		HandleId: e.HandleId,
	}
}

type LoreStoragePutItemFFI struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Dedup tag stored alongside the content hash in the resulting address */
	Context LoreContext
	/* Borrowed view into caller memory; bytes must live until `Complete` fires */
	Data LoreBytesFFI
	/* Opt into remote upload — honored on the remote path, ignored local-only */
	RemoteWrite uint8
	/* Tag the fragment with `PayloadLocalCachePriority` so future remote reads always cache it locally */
	LocalCache uint8
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery uint8
	/* Leaf fragment size cap for large buffers; `0` lets `write_content` choose. Ignored
	for buffers under `FRAGMENT_SIZE_THRESHOLD` */
	FixedSizeChunk uint64
}

type LoreStoragePutItem struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Dedup tag stored alongside the content hash in the resulting address */
	Context LoreContext
	/* Borrowed view into caller memory; bytes must live until `Complete` fires */
	Data LoreBytes
	/* Opt into remote upload — honored on the remote path, ignored local-only */
	RemoteWrite bool
	/* Tag the fragment with `PayloadLocalCachePriority` so future remote reads always cache it locally */
	LocalCache bool
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery bool
	/* Leaf fragment size cap for large buffers; `0` lets `write_content` choose. Ignored
	for buffers under `FRAGMENT_SIZE_THRESHOLD` */
	FixedSizeChunk uint64
}

func NewLoreStoragePutItem(opts LoreStoragePutItem) (LoreStoragePutItemFFI, func()) {
	valData, cleanupData := NewLoreBytes(opts.Data)
	valRemoteWrite, cleanupRemoteWrite := Newuint8(opts.RemoteWrite)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)
	valRemoteQuery, cleanupRemoteQuery := Newuint8(opts.RemoteQuery)

	cleanup := func() {
		cleanupData()
		cleanupRemoteWrite()
		cleanupLocalCache()
		cleanupRemoteQuery()
	}

	return LoreStoragePutItemFFI{
		Id:             opts.Id,
		Partition:      opts.Partition,
		Context:        opts.Context,
		Data:           valData,
		RemoteWrite:    valRemoteWrite,
		LocalCache:     valLocalCache,
		RemoteQuery:    valRemoteQuery,
		FixedSizeChunk: opts.FixedSizeChunk,
	}, cleanup
}

func (e *LoreStoragePutItemFFI) Clone() LoreStoragePutItem {
	return LoreStoragePutItem{
		Id:             e.Id,
		Partition:      e.Partition,
		Context:        e.Context,
		Data:           e.Data.Clone(),
		RemoteWrite:    e.RemoteWrite != 0,
		LocalCache:     e.LocalCache != 0,
		RemoteQuery:    e.RemoteQuery != 0,
		FixedSizeChunk: e.FixedSizeChunk,
	}
}

type LoreBytesMutFFI struct {
	/* Pointer to the start of the writable slice. */
	Ptr unsafe.Pointer
	/* Number of bytes available behind `ptr`. */
	Len uintptr
}

type LoreBytesMut struct {
	/* Pointer to the start of the writable slice. */
	Ptr unsafe.Pointer
	/* Number of bytes available behind `ptr`. */
	Len uintptr
}

func NewLoreBytesMut(opts LoreBytesMut) (LoreBytesMutFFI, func()) {

	cleanup := func() {
	}

	return LoreBytesMutFFI{
		Ptr: opts.Ptr,
		Len: opts.Len,
	}, cleanup
}

func (e *LoreBytesMutFFI) Clone() LoreBytesMut {
	return LoreBytesMut{
		Ptr: e.Ptr,
		Len: e.Len,
	}
}

type LoreStorageGetItemFFI struct {
	/* Caller-chosen id echoed back in every event for this item */
	Id uint64
	/* Partition to read from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to read; `hash == Hash::default()` short-circuits to an empty buffer */
	Address LoreAddress
	/* First content byte to read, counted from the start of the decompressed content.
	Past the end of the content rejects with `INVALID_ARGUMENTS` */
	Offset uint64
	/* Content bytes to read from `offset`; `0` reads to the end. A range reaching past the
	end is clamped to it, so `GET_DATA` may carry fewer bytes than asked for */
	Length uint64
	/* Stream one `GET_DATA` per leaf fragment instead of a single reassembled buffer. A read
	that fails partway reports the failure on `GET_ITEM_COMPLETE` rather than ending short
	with a success code */
	Streaming uint8
	/* Cache fetched bytes in the local store, as they always are for a fragment written with
	`PayloadLocalCachePriority` or one of revision state. A fetched fragment whose bytes are not
	cached is still written to the local store as an entry without its payload, so a put of
	the same content uploads nothing. Either is marked stored durable */
	LocalCache uint8
	/* Writable buffer receiving the requested range, `len` stating its capacity. Zero-initialized
	selects `GET_DATA` delivery.

	The capacity is the limit: a range exceeding it fails the item with
	`Oversized` rather than truncating. `GET_HEADER` reports the whole
	content's size, which with `offset` and `length` gives the bytes written; no `GET_DATA`
	follows, and `streaming` is ignored. The buffer holds unspecified bytes when the item fails. */
	DataOut LoreBytesMutFFI
}

type LoreStorageGetItem struct {
	/* Caller-chosen id echoed back in every event for this item */
	Id uint64
	/* Partition to read from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to read; `hash == Hash::default()` short-circuits to an empty buffer */
	Address LoreAddress
	/* First content byte to read, counted from the start of the decompressed content.
	Past the end of the content rejects with `INVALID_ARGUMENTS` */
	Offset uint64
	/* Content bytes to read from `offset`; `0` reads to the end. A range reaching past the
	end is clamped to it, so `GET_DATA` may carry fewer bytes than asked for */
	Length uint64
	/* Stream one `GET_DATA` per leaf fragment instead of a single reassembled buffer. A read
	that fails partway reports the failure on `GET_ITEM_COMPLETE` rather than ending short
	with a success code */
	Streaming bool
	/* Cache fetched bytes in the local store, as they always are for a fragment written with
	`PayloadLocalCachePriority` or one of revision state. A fetched fragment whose bytes are not
	cached is still written to the local store as an entry without its payload, so a put of
	the same content uploads nothing. Either is marked stored durable */
	LocalCache bool
	/* Writable buffer receiving the requested range, `len` stating its capacity. Zero-initialized
	selects `GET_DATA` delivery.

	The capacity is the limit: a range exceeding it fails the item with
	`Oversized` rather than truncating. `GET_HEADER` reports the whole
	content's size, which with `offset` and `length` gives the bytes written; no `GET_DATA`
	follows, and `streaming` is ignored. The buffer holds unspecified bytes when the item fails. */
	DataOut LoreBytesMut
}

func NewLoreStorageGetItem(opts LoreStorageGetItem) (LoreStorageGetItemFFI, func()) {
	valStreaming, cleanupStreaming := Newuint8(opts.Streaming)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)
	valDataOut, cleanupDataOut := NewLoreBytesMut(opts.DataOut)

	cleanup := func() {
		cleanupStreaming()
		cleanupLocalCache()
		cleanupDataOut()
	}

	return LoreStorageGetItemFFI{
		Id:         opts.Id,
		Partition:  opts.Partition,
		Address:    opts.Address,
		Offset:     opts.Offset,
		Length:     opts.Length,
		Streaming:  valStreaming,
		LocalCache: valLocalCache,
		DataOut:    valDataOut,
	}, cleanup
}

func (e *LoreStorageGetItemFFI) Clone() LoreStorageGetItem {
	return LoreStorageGetItem{
		Id:         e.Id,
		Partition:  e.Partition,
		Address:    e.Address,
		Offset:     e.Offset,
		Length:     e.Length,
		Streaming:  e.Streaming != 0,
		LocalCache: e.LocalCache != 0,
		DataOut:    e.DataOut.Clone(),
	}
}

type LoreStorageGetResolvedItemFFI struct {
	/* Caller-chosen id echoed back in every event for this item */
	Id uint64
	/* Partition to resolve and read within; the zero/default partition rejects with
	`INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to resolve, always read as `KeyType::Resolve` */
	Key LoreHash
	/* Paired with the resolved hash to address the immutable read; the mutable store yields
	only a hash. */
	Context LoreContext
	/* Stream one `GET_DATA` per leaf fragment instead of a single reassembled buffer, as
	`lore_storage_get` does. Peak memory then follows the fragment size rather than the
	content size, which is what makes a key naming something large usable. A read that fails
	partway reports the failure on `GET_ITEM_COMPLETE` rather than ending short with a
	success code */
	Streaming uint8
	/* Cache fetched bytes in the local store, as they always are for a fragment written with
	`PayloadLocalCachePriority` or one of revision state. A fetched fragment whose bytes are not
	cached is still written to the local store as an entry without its payload, so a put of
	the same content uploads nothing. Either is marked stored durable */
	LocalCache uint8
	/* Deliver one `GET_FRAGMENT` per leaf fragment in content order in place of `GET_DATA`, each
	carrying the leaf's fragment and its payload as stored, with `streaming` ignored. No leaf
	is expanded or checked against its hash. A hole of the content arrives as a `GET_FRAGMENT`
	whose fragment has a `size_payload` of zero and no payload, covering `size_content` bytes
	that read as zeros. An item with `data_out` supplied rejects with `INVALID_ARGUMENTS` */
	Fragments uint8
	/* Writable buffer receiving the content, `len` stating its capacity. Zero-initialized selects
	delivery in events.

	The capacity is the limit: content exceeding it fails the item with
	`Oversized` rather than truncating. `GET_HEADER` reports the content
	size, no `GET_DATA` follows, and `streaming` is ignored. The buffer holds unspecified bytes
	when the item fails. */
	DataOut LoreBytesMutFFI
}

type LoreStorageGetResolvedItem struct {
	/* Caller-chosen id echoed back in every event for this item */
	Id uint64
	/* Partition to resolve and read within; the zero/default partition rejects with
	`INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to resolve, always read as `KeyType::Resolve` */
	Key LoreHash
	/* Paired with the resolved hash to address the immutable read; the mutable store yields
	only a hash. */
	Context LoreContext
	/* Stream one `GET_DATA` per leaf fragment instead of a single reassembled buffer, as
	`lore_storage_get` does. Peak memory then follows the fragment size rather than the
	content size, which is what makes a key naming something large usable. A read that fails
	partway reports the failure on `GET_ITEM_COMPLETE` rather than ending short with a
	success code */
	Streaming bool
	/* Cache fetched bytes in the local store, as they always are for a fragment written with
	`PayloadLocalCachePriority` or one of revision state. A fetched fragment whose bytes are not
	cached is still written to the local store as an entry without its payload, so a put of
	the same content uploads nothing. Either is marked stored durable */
	LocalCache bool
	/* Deliver one `GET_FRAGMENT` per leaf fragment in content order in place of `GET_DATA`, each
	carrying the leaf's fragment and its payload as stored, with `streaming` ignored. No leaf
	is expanded or checked against its hash. A hole of the content arrives as a `GET_FRAGMENT`
	whose fragment has a `size_payload` of zero and no payload, covering `size_content` bytes
	that read as zeros. An item with `data_out` supplied rejects with `INVALID_ARGUMENTS` */
	Fragments bool
	/* Writable buffer receiving the content, `len` stating its capacity. Zero-initialized selects
	delivery in events.

	The capacity is the limit: content exceeding it fails the item with
	`Oversized` rather than truncating. `GET_HEADER` reports the content
	size, no `GET_DATA` follows, and `streaming` is ignored. The buffer holds unspecified bytes
	when the item fails. */
	DataOut LoreBytesMut
}

func NewLoreStorageGetResolvedItem(opts LoreStorageGetResolvedItem) (LoreStorageGetResolvedItemFFI, func()) {
	valStreaming, cleanupStreaming := Newuint8(opts.Streaming)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)
	valFragments, cleanupFragments := Newuint8(opts.Fragments)
	valDataOut, cleanupDataOut := NewLoreBytesMut(opts.DataOut)

	cleanup := func() {
		cleanupStreaming()
		cleanupLocalCache()
		cleanupFragments()
		cleanupDataOut()
	}

	return LoreStorageGetResolvedItemFFI{
		Id:         opts.Id,
		Partition:  opts.Partition,
		Key:        opts.Key,
		Context:    opts.Context,
		Streaming:  valStreaming,
		LocalCache: valLocalCache,
		Fragments:  valFragments,
		DataOut:    valDataOut,
	}, cleanup
}

func (e *LoreStorageGetResolvedItemFFI) Clone() LoreStorageGetResolvedItem {
	return LoreStorageGetResolvedItem{
		Id:         e.Id,
		Partition:  e.Partition,
		Key:        e.Key,
		Context:    e.Context,
		Streaming:  e.Streaming != 0,
		LocalCache: e.LocalCache != 0,
		Fragments:  e.Fragments != 0,
		DataOut:    e.DataOut.Clone(),
	}
}

type LoreStoragePutResolvedItemFFI struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to publish the stored hash under; a zero key rejects with `INVALID_ARGUMENTS` */
	Key LoreHash
	/* Dedup tag stored alongside the content hash in the resulting address, and the context a
	later `get_resolved` must read the key at */
	Context LoreContext
	/* Borrowed view into caller memory; bytes must live until `Complete` fires. A zero-length
	buffer removes the key's mapping instead of publishing one */
	Data LoreBytesFFI
	/* Also publish the content and the mapping to the remote; ignored when the handle has no
	remote or the call is offline/local */
	RemoteWrite uint8
	/* Tag the fragment with `PayloadLocalCachePriority` so future remote reads always cache it
	locally */
	LocalCache uint8
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery uint8
	/* Leaf fragment size cap for large buffers; `0` lets the writer choose. Ignored for buffers
	under `FRAGMENT_SIZE_THRESHOLD` */
	FixedSizeChunk uint64
}

type LoreStoragePutResolvedItem struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to publish the stored hash under; a zero key rejects with `INVALID_ARGUMENTS` */
	Key LoreHash
	/* Dedup tag stored alongside the content hash in the resulting address, and the context a
	later `get_resolved` must read the key at */
	Context LoreContext
	/* Borrowed view into caller memory; bytes must live until `Complete` fires. A zero-length
	buffer removes the key's mapping instead of publishing one */
	Data LoreBytes
	/* Also publish the content and the mapping to the remote; ignored when the handle has no
	remote or the call is offline/local */
	RemoteWrite bool
	/* Tag the fragment with `PayloadLocalCachePriority` so future remote reads always cache it
	locally */
	LocalCache bool
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery bool
	/* Leaf fragment size cap for large buffers; `0` lets the writer choose. Ignored for buffers
	under `FRAGMENT_SIZE_THRESHOLD` */
	FixedSizeChunk uint64
}

func NewLoreStoragePutResolvedItem(opts LoreStoragePutResolvedItem) (LoreStoragePutResolvedItemFFI, func()) {
	valData, cleanupData := NewLoreBytes(opts.Data)
	valRemoteWrite, cleanupRemoteWrite := Newuint8(opts.RemoteWrite)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)
	valRemoteQuery, cleanupRemoteQuery := Newuint8(opts.RemoteQuery)

	cleanup := func() {
		cleanupData()
		cleanupRemoteWrite()
		cleanupLocalCache()
		cleanupRemoteQuery()
	}

	return LoreStoragePutResolvedItemFFI{
		Id:             opts.Id,
		Partition:      opts.Partition,
		Key:            opts.Key,
		Context:        opts.Context,
		Data:           valData,
		RemoteWrite:    valRemoteWrite,
		LocalCache:     valLocalCache,
		RemoteQuery:    valRemoteQuery,
		FixedSizeChunk: opts.FixedSizeChunk,
	}, cleanup
}

func (e *LoreStoragePutResolvedItemFFI) Clone() LoreStoragePutResolvedItem {
	return LoreStoragePutResolvedItem{
		Id:             e.Id,
		Partition:      e.Partition,
		Key:            e.Key,
		Context:        e.Context,
		Data:           e.Data.Clone(),
		RemoteWrite:    e.RemoteWrite != 0,
		LocalCache:     e.LocalCache != 0,
		RemoteQuery:    e.RemoteQuery != 0,
		FixedSizeChunk: e.FixedSizeChunk,
	}
}

type LoreStorageGetMetadataItemFFI struct {
	/* Caller-chosen id echoed back in `GET_METADATA_ITEM_COMPLETE` */
	Id uint64
	/* Partition to look up; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to look up; `hash == Hash::default()` short-circuits to an empty fragment */
	Address LoreAddress
}

type LoreStorageGetMetadataItem struct {
	/* Caller-chosen id echoed back in `GET_METADATA_ITEM_COMPLETE` */
	Id uint64
	/* Partition to look up; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to look up; `hash == Hash::default()` short-circuits to an empty fragment */
	Address LoreAddress
}

func NewLoreStorageGetMetadataItem(opts LoreStorageGetMetadataItem) (LoreStorageGetMetadataItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageGetMetadataItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		Address:   opts.Address,
	}, cleanup
}

func (e *LoreStorageGetMetadataItemFFI) Clone() LoreStorageGetMetadataItem {
	return LoreStorageGetMetadataItem{
		Id:        e.Id,
		Partition: e.Partition,
		Address:   e.Address,
	}
}

type LoreStorageObliterateItemFFI struct {
	/* Caller-chosen id echoed back in `OBLITERATE_ITEM_COMPLETE` */
	Id uint64
	/* Partition to delete from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to delete; absence on a side is idempotent success for that side */
	Address LoreAddress
}

type LoreStorageObliterateItem struct {
	/* Caller-chosen id echoed back in `OBLITERATE_ITEM_COMPLETE` */
	Id uint64
	/* Partition to delete from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to delete; absence on a side is idempotent success for that side */
	Address LoreAddress
}

func NewLoreStorageObliterateItem(opts LoreStorageObliterateItem) (LoreStorageObliterateItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageObliterateItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		Address:   opts.Address,
	}, cleanup
}

func (e *LoreStorageObliterateItemFFI) Clone() LoreStorageObliterateItem {
	return LoreStorageObliterateItem{
		Id:        e.Id,
		Partition: e.Partition,
		Address:   e.Address,
	}
}

type LoreStorageMutableLoadItemFFI struct {
	/* Caller-chosen id echoed back in `MUTABLE_LOAD_ITEM_COMPLETE` */
	Id uint64
	/* Partition (repository) to read from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Key to read */
	Key LoreHash
	/* Kind of value the key refers to */
	KeyType LoreKeyType
}

type LoreStorageMutableLoadItem struct {
	/* Caller-chosen id echoed back in `MUTABLE_LOAD_ITEM_COMPLETE` */
	Id uint64
	/* Partition (repository) to read from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Key to read */
	Key LoreHash
	/* Kind of value the key refers to */
	KeyType LoreKeyType
}

func NewLoreStorageMutableLoadItem(opts LoreStorageMutableLoadItem) (LoreStorageMutableLoadItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageMutableLoadItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		Key:       opts.Key,
		KeyType:   opts.KeyType,
	}, cleanup
}

func (e *LoreStorageMutableLoadItemFFI) Clone() LoreStorageMutableLoadItem {
	return LoreStorageMutableLoadItem{
		Id:        e.Id,
		Partition: e.Partition,
		Key:       e.Key,
		KeyType:   e.KeyType,
	}
}

type LoreStorageMutableStoreItemFFI struct {
	/* Caller-chosen id echoed back in `MUTABLE_STORE_ITEM_COMPLETE` */
	Id uint64
	/* Partition (repository) to write to; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Key to write */
	Key LoreHash
	/* Value to store; the null value (`Hash::default()`) removes the key */
	Value LoreHash
	/* Kind of value the key refers to */
	KeyType LoreKeyType
}

type LoreStorageMutableStoreItem struct {
	/* Caller-chosen id echoed back in `MUTABLE_STORE_ITEM_COMPLETE` */
	Id uint64
	/* Partition (repository) to write to; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Key to write */
	Key LoreHash
	/* Value to store; the null value (`Hash::default()`) removes the key */
	Value LoreHash
	/* Kind of value the key refers to */
	KeyType LoreKeyType
}

func NewLoreStorageMutableStoreItem(opts LoreStorageMutableStoreItem) (LoreStorageMutableStoreItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageMutableStoreItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		Key:       opts.Key,
		Value:     opts.Value,
		KeyType:   opts.KeyType,
	}, cleanup
}

func (e *LoreStorageMutableStoreItemFFI) Clone() LoreStorageMutableStoreItem {
	return LoreStorageMutableStoreItem{
		Id:        e.Id,
		Partition: e.Partition,
		Key:       e.Key,
		Value:     e.Value,
		KeyType:   e.KeyType,
	}
}

type LoreStorageMutableCompareAndSwapItemFFI struct {
	/* Caller-chosen id echoed back in `MUTABLE_COMPARE_AND_SWAP_ITEM_COMPLETE` */
	Id uint64
	/* Partition (repository) to act on; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Key to swap */
	Key LoreHash
	/* Value the key must currently hold for the swap to take effect (null matches an absent key) */
	Expected LoreHash
	/* Value to store when the swap takes effect; the null value removes the key */
	Value LoreHash
	/* Kind of value the key refers to */
	KeyType LoreKeyType
}

type LoreStorageMutableCompareAndSwapItem struct {
	/* Caller-chosen id echoed back in `MUTABLE_COMPARE_AND_SWAP_ITEM_COMPLETE` */
	Id uint64
	/* Partition (repository) to act on; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Key to swap */
	Key LoreHash
	/* Value the key must currently hold for the swap to take effect (null matches an absent key) */
	Expected LoreHash
	/* Value to store when the swap takes effect; the null value removes the key */
	Value LoreHash
	/* Kind of value the key refers to */
	KeyType LoreKeyType
}

func NewLoreStorageMutableCompareAndSwapItem(opts LoreStorageMutableCompareAndSwapItem) (LoreStorageMutableCompareAndSwapItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageMutableCompareAndSwapItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		Key:       opts.Key,
		Expected:  opts.Expected,
		Value:     opts.Value,
		KeyType:   opts.KeyType,
	}, cleanup
}

func (e *LoreStorageMutableCompareAndSwapItemFFI) Clone() LoreStorageMutableCompareAndSwapItem {
	return LoreStorageMutableCompareAndSwapItem{
		Id:        e.Id,
		Partition: e.Partition,
		Key:       e.Key,
		Expected:  e.Expected,
		Value:     e.Value,
		KeyType:   e.KeyType,
	}
}

type LoreStorageMutableListItemFFI struct {
	/* Caller-chosen id echoed back on every entry and the terminal event */
	Id uint64
	/* Partition (repository) to list; the zero/default partition lists every accessible partition */
	Partition LorePartition
	/* Kind of value to list */
	KeyType LoreKeyType
}

type LoreStorageMutableListItem struct {
	/* Caller-chosen id echoed back on every entry and the terminal event */
	Id uint64
	/* Partition (repository) to list; the zero/default partition lists every accessible partition */
	Partition LorePartition
	/* Kind of value to list */
	KeyType LoreKeyType
}

func NewLoreStorageMutableListItem(opts LoreStorageMutableListItem) (LoreStorageMutableListItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageMutableListItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		KeyType:   opts.KeyType,
	}, cleanup
}

func (e *LoreStorageMutableListItemFFI) Clone() LoreStorageMutableListItem {
	return LoreStorageMutableListItem{
		Id:        e.Id,
		Partition: e.Partition,
		KeyType:   e.KeyType,
	}
}

type LoreStorageCopyItemFFI struct {
	/* Caller-chosen id echoed back in `COPY_ITEM_COMPLETE` */
	Id uint64
	/* Source partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	SourcePartition LorePartition
	/* Destination partition; zero/default rejects, as does an exact `(source_partition, source
	context)` match (no-op) — a different `target_context` enables in-partition duplication */
	TargetPartition LorePartition
	/* Source content address; its `hash` carries over to the destination address unchanged */
	SourceAddress LoreAddress
	/* Dedup tag for the destination address `(target_partition, source_address.hash,
	target_context)`; may match the source tag or re-tag the payload */
	TargetContext LoreContext
}

type LoreStorageCopyItem struct {
	/* Caller-chosen id echoed back in `COPY_ITEM_COMPLETE` */
	Id uint64
	/* Source partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	SourcePartition LorePartition
	/* Destination partition; zero/default rejects, as does an exact `(source_partition, source
	context)` match (no-op) — a different `target_context` enables in-partition duplication */
	TargetPartition LorePartition
	/* Source content address; its `hash` carries over to the destination address unchanged */
	SourceAddress LoreAddress
	/* Dedup tag for the destination address `(target_partition, source_address.hash,
	target_context)`; may match the source tag or re-tag the payload */
	TargetContext LoreContext
}

func NewLoreStorageCopyItem(opts LoreStorageCopyItem) (LoreStorageCopyItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageCopyItemFFI{
		Id:              opts.Id,
		SourcePartition: opts.SourcePartition,
		TargetPartition: opts.TargetPartition,
		SourceAddress:   opts.SourceAddress,
		TargetContext:   opts.TargetContext,
	}, cleanup
}

func (e *LoreStorageCopyItemFFI) Clone() LoreStorageCopyItem {
	return LoreStorageCopyItem{
		Id:              e.Id,
		SourcePartition: e.SourcePartition,
		TargetPartition: e.TargetPartition,
		SourceAddress:   e.SourceAddress,
		TargetContext:   e.TargetContext,
	}
}

type LoreStoragePutFileItemFFI struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Dedup tag stored alongside the content hash in the resulting address */
	Context LoreContext
	/* Source path; empty, missing, or non-file rejects with `INVALID_ARGUMENTS`; a zero-length
	file maps to the zero-hash address */
	Path LoreString
	/* Opt into remote upload — honored on the remote path, ignored local-only */
	RemoteWrite uint8
	/* Tag the resulting fragment with `PayloadLocalCachePriority` so future remote reads always cache it locally */
	LocalCache uint8
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery uint8
	/* Read only the ranges of the file the file system holds data for, and store each hole between
	them as a hole in the fragment list: never read, hashed or stored. A hole is a range holding
	no data, never written, or allocated and never written (an unwritten extent), as the file
	system's extent map tells on Linux and `SEEK_DATA` on macOS, each with the file synced
	first. APFS allocates a hole of under 16 MiB beside data as zeros when it writes that data
	out, so such a range is data there. On Windows, on NTFS, everything at or past the
	file's valid data length was never written and is a hole, in a file that is sparse or not;
	below it, and on any other file system, a hole is a range a sparse file leaves unallocated,
	and every allocated range is data. Where the put cannot write the file's data out first, as
	for a read-only file or while another handle to it shares no write access, the whole file
	is data, with no hole, and so is a file whose data its file system may keep elsewhere until
	it is read, as a cloud placeholder, an offline file or one behind a reparse point. Without
	this field the file is read whole, and nothing here applies.
	Zeros written to the file are data and stored as such: a file with a hole and the same file
	with zeros written over it get different addresses, unless the file system itself leaves
	those zeros unallocated, as NTFS can for a small write of zeros alone in an allocation unit
	of a sparse file: then they are a hole. A file larger than one fragment that has holes gets
	a different address than it gets without this; one without holes gets the same.
	`lore_storage_get_file` leaves each hole unwritten, a hole of the file it writes. The field
	sits in what was padding, after `remote_query`, so zero the whole item before setting its
	fields, as for `remote_query` */
	SkipHoles uint8
	/* Leaf fragment size cap for large files; `0` lets `write_content` choose */
	FixedSizeChunk uint64
}

type LoreStoragePutFileItem struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Dedup tag stored alongside the content hash in the resulting address */
	Context LoreContext
	/* Source path; empty, missing, or non-file rejects with `INVALID_ARGUMENTS`; a zero-length
	file maps to the zero-hash address */
	Path string
	/* Opt into remote upload — honored on the remote path, ignored local-only */
	RemoteWrite bool
	/* Tag the resulting fragment with `PayloadLocalCachePriority` so future remote reads always cache it locally */
	LocalCache bool
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery bool
	/* Read only the ranges of the file the file system holds data for, and store each hole between
	them as a hole in the fragment list: never read, hashed or stored. A hole is a range holding
	no data, never written, or allocated and never written (an unwritten extent), as the file
	system's extent map tells on Linux and `SEEK_DATA` on macOS, each with the file synced
	first. APFS allocates a hole of under 16 MiB beside data as zeros when it writes that data
	out, so such a range is data there. On Windows, on NTFS, everything at or past the
	file's valid data length was never written and is a hole, in a file that is sparse or not;
	below it, and on any other file system, a hole is a range a sparse file leaves unallocated,
	and every allocated range is data. Where the put cannot write the file's data out first, as
	for a read-only file or while another handle to it shares no write access, the whole file
	is data, with no hole, and so is a file whose data its file system may keep elsewhere until
	it is read, as a cloud placeholder, an offline file or one behind a reparse point. Without
	this field the file is read whole, and nothing here applies.
	Zeros written to the file are data and stored as such: a file with a hole and the same file
	with zeros written over it get different addresses, unless the file system itself leaves
	those zeros unallocated, as NTFS can for a small write of zeros alone in an allocation unit
	of a sparse file: then they are a hole. A file larger than one fragment that has holes gets
	a different address than it gets without this; one without holes gets the same.
	`lore_storage_get_file` leaves each hole unwritten, a hole of the file it writes. The field
	sits in what was padding, after `remote_query`, so zero the whole item before setting its
	fields, as for `remote_query` */
	SkipHoles bool
	/* Leaf fragment size cap for large files; `0` lets `write_content` choose */
	FixedSizeChunk uint64
}

func NewLoreStoragePutFileItem(opts LoreStoragePutFileItem) (LoreStoragePutFileItemFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valRemoteWrite, cleanupRemoteWrite := Newuint8(opts.RemoteWrite)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)
	valRemoteQuery, cleanupRemoteQuery := Newuint8(opts.RemoteQuery)
	valSkipHoles, cleanupSkipHoles := Newuint8(opts.SkipHoles)

	cleanup := func() {
		cleanupPath()
		cleanupRemoteWrite()
		cleanupLocalCache()
		cleanupRemoteQuery()
		cleanupSkipHoles()
	}

	return LoreStoragePutFileItemFFI{
		Id:             opts.Id,
		Partition:      opts.Partition,
		Context:        opts.Context,
		Path:           valPath,
		RemoteWrite:    valRemoteWrite,
		LocalCache:     valLocalCache,
		RemoteQuery:    valRemoteQuery,
		SkipHoles:      valSkipHoles,
		FixedSizeChunk: opts.FixedSizeChunk,
	}, cleanup
}

func (e *LoreStoragePutFileItemFFI) Clone() LoreStoragePutFileItem {
	return LoreStoragePutFileItem{
		Id:             e.Id,
		Partition:      e.Partition,
		Context:        e.Context,
		Path:           e.Path.Clone(),
		RemoteWrite:    e.RemoteWrite != 0,
		LocalCache:     e.LocalCache != 0,
		RemoteQuery:    e.RemoteQuery != 0,
		SkipHoles:      e.SkipHoles != 0,
		FixedSizeChunk: e.FixedSizeChunk,
	}
}

type LoreStorageGetFileItemFFI struct {
	/* Caller-chosen id echoed back in `GET_ITEM_COMPLETE` */
	Id uint64
	/* Partition to read from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to read; `hash == Hash::default()` truncates `path` to zero bytes */
	Address LoreAddress
	/* Destination path, which takes one get at a time; empty rejects with `INVALID_ARGUMENTS`.
	Multi-fragment writes go through `<path>.loretmp`, renamed into place atomically */
	Path LoreString
	/* First content byte to write, counted from the start of the decompressed content.
	Past the end of the content rejects with `INVALID_ARGUMENTS` */
	Offset uint64
	/* Content bytes to write from `offset`; `0` writes to the end. The file holds exactly the
	requested range starting at its own first byte, and is sized to it */
	Length uint64
	/* Cache fetched fragments in the local store, not just write them to `path`, as they always
	are for a fragment written with `PayloadLocalCachePriority` or one of revision state. A
	fetched fragment that is not cached is still written to the local store as an entry
	without its payload, so a put of the same content uploads nothing. Either is marked stored
	durable */
	LocalCache uint8
}

type LoreStorageGetFileItem struct {
	/* Caller-chosen id echoed back in `GET_ITEM_COMPLETE` */
	Id uint64
	/* Partition to read from; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Content address to read; `hash == Hash::default()` truncates `path` to zero bytes */
	Address LoreAddress
	/* Destination path, which takes one get at a time; empty rejects with `INVALID_ARGUMENTS`.
	Multi-fragment writes go through `<path>.loretmp`, renamed into place atomically */
	Path string
	/* First content byte to write, counted from the start of the decompressed content.
	Past the end of the content rejects with `INVALID_ARGUMENTS` */
	Offset uint64
	/* Content bytes to write from `offset`; `0` writes to the end. The file holds exactly the
	requested range starting at its own first byte, and is sized to it */
	Length uint64
	/* Cache fetched fragments in the local store, not just write them to `path`, as they always
	are for a fragment written with `PayloadLocalCachePriority` or one of revision state. A
	fetched fragment that is not cached is still written to the local store as an entry
	without its payload, so a put of the same content uploads nothing. Either is marked stored
	durable */
	LocalCache bool
}

func NewLoreStorageGetFileItem(opts LoreStorageGetFileItem) (LoreStorageGetFileItemFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)

	cleanup := func() {
		cleanupPath()
		cleanupLocalCache()
	}

	return LoreStorageGetFileItemFFI{
		Id:         opts.Id,
		Partition:  opts.Partition,
		Address:    opts.Address,
		Path:       valPath,
		Offset:     opts.Offset,
		Length:     opts.Length,
		LocalCache: valLocalCache,
	}, cleanup
}

func (e *LoreStorageGetFileItemFFI) Clone() LoreStorageGetFileItem {
	return LoreStorageGetFileItem{
		Id:         e.Id,
		Partition:  e.Partition,
		Address:    e.Address,
		Path:       e.Path.Clone(),
		Offset:     e.Offset,
		Length:     e.Length,
		LocalCache: e.LocalCache != 0,
	}
}

type LoreStoragePutFileResolvedItemFFI struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to publish the stored hash under; a zero key rejects with `INVALID_ARGUMENTS` */
	Key LoreHash
	/* Dedup tag stored alongside the content hash in the resulting address, and the context a
	later `get_file_resolved` must read the key at */
	Context LoreContext
	/* Source path; empty, missing, or non-file rejects with `INVALID_ARGUMENTS`. A zero-length
	file removes the key's mapping instead of publishing one */
	Path LoreString
	/* Also publish the content and the mapping to the remote; ignored when the handle has no
	remote or the call is offline/local */
	RemoteWrite uint8
	/* Tag the fragments with `PayloadLocalCachePriority` so future remote reads always cache them
	locally */
	LocalCache uint8
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery uint8
	/* Store each hole of the file as a hole in the fragment list rather than reading it, as
	`lore_storage_put_file` does. The field sits in what was padding, after `remote_query`, so
	zero the whole item before setting its fields, as for `remote_query` */
	SkipHoles uint8
	/* Leaf fragment size cap for large files; `0` lets the writer choose. Ignored for files under
	`FRAGMENT_SIZE_THRESHOLD` */
	FixedSizeChunk uint64
}

type LoreStoragePutFileResolvedItem struct {
	/* Caller-chosen id echoed back in `PUT_ITEM_COMPLETE` */
	Id uint64
	/* Target partition; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to publish the stored hash under; a zero key rejects with `INVALID_ARGUMENTS` */
	Key LoreHash
	/* Dedup tag stored alongside the content hash in the resulting address, and the context a
	later `get_file_resolved` must read the key at */
	Context LoreContext
	/* Source path; empty, missing, or non-file rejects with `INVALID_ARGUMENTS`. A zero-length
	file removes the key's mapping instead of publishing one */
	Path string
	/* Also publish the content and the mapping to the remote; ignored when the handle has no
	remote or the call is offline/local */
	RemoteWrite bool
	/* Tag the fragments with `PayloadLocalCachePriority` so future remote reads always cache them
	locally */
	LocalCache bool
	/* Ask the remote whether it already holds each fragment at its exact address before
	compressing and uploading it, and upload none it holds. With `local_cache`, a fragment the
	remote holds is still compressed for the local copy, and only its upload is spared. Costs a
	round trip per fragment the local store does not know as stored remotely. A fragment it
	knows under another context the remote holds is copied from there first, and asked about
	only if the remote refuses the copy. Takes effect only where `remote_write` does. The field
	sits in what was padding, so zero the whole item with `memset`, or give it static storage,
	before setting its fields: a non-zero padding byte from a caller built against an older
	header turns the query on */
	RemoteQuery bool
	/* Store each hole of the file as a hole in the fragment list rather than reading it, as
	`lore_storage_put_file` does. The field sits in what was padding, after `remote_query`, so
	zero the whole item before setting its fields, as for `remote_query` */
	SkipHoles bool
	/* Leaf fragment size cap for large files; `0` lets the writer choose. Ignored for files under
	`FRAGMENT_SIZE_THRESHOLD` */
	FixedSizeChunk uint64
}

func NewLoreStoragePutFileResolvedItem(opts LoreStoragePutFileResolvedItem) (LoreStoragePutFileResolvedItemFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valRemoteWrite, cleanupRemoteWrite := Newuint8(opts.RemoteWrite)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)
	valRemoteQuery, cleanupRemoteQuery := Newuint8(opts.RemoteQuery)
	valSkipHoles, cleanupSkipHoles := Newuint8(opts.SkipHoles)

	cleanup := func() {
		cleanupPath()
		cleanupRemoteWrite()
		cleanupLocalCache()
		cleanupRemoteQuery()
		cleanupSkipHoles()
	}

	return LoreStoragePutFileResolvedItemFFI{
		Id:             opts.Id,
		Partition:      opts.Partition,
		Key:            opts.Key,
		Context:        opts.Context,
		Path:           valPath,
		RemoteWrite:    valRemoteWrite,
		LocalCache:     valLocalCache,
		RemoteQuery:    valRemoteQuery,
		SkipHoles:      valSkipHoles,
		FixedSizeChunk: opts.FixedSizeChunk,
	}, cleanup
}

func (e *LoreStoragePutFileResolvedItemFFI) Clone() LoreStoragePutFileResolvedItem {
	return LoreStoragePutFileResolvedItem{
		Id:             e.Id,
		Partition:      e.Partition,
		Key:            e.Key,
		Context:        e.Context,
		Path:           e.Path.Clone(),
		RemoteWrite:    e.RemoteWrite != 0,
		LocalCache:     e.LocalCache != 0,
		RemoteQuery:    e.RemoteQuery != 0,
		SkipHoles:      e.SkipHoles != 0,
		FixedSizeChunk: e.FixedSizeChunk,
	}
}

type LoreStorageGetFileResolvedItemFFI struct {
	/* Caller-chosen id echoed back in `GET_ITEM_COMPLETE` */
	Id uint64
	/* Partition to resolve and read within; the zero/default partition rejects with
	`INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to resolve, always read as `KeyType::Resolve`; a zero key rejects with
	`INVALID_ARGUMENTS` */
	Key LoreHash
	/* Paired with the resolved hash to address the immutable read; the mutable store yields only
	a hash */
	Context LoreContext
	/* Destination path, which takes one get at a time; empty rejects with `INVALID_ARGUMENTS`.
	Multi-fragment writes go through `<path>.loretmp`, renamed into place atomically */
	Path LoreString
	/* First content byte to write, counted from the start of the decompressed content. Past the
	end of the content rejects with `INVALID_ARGUMENTS` */
	Offset uint64
	/* Content bytes to write from `offset`; `0` writes to the end. The file holds exactly the
	requested range starting at its own first byte, and is sized to it */
	Length uint64
	/* Cache fetched fragments and the mapping in the local store, not just write the content to
	`path`, as fragments written with `PayloadLocalCachePriority`, and those of revision state,
	always are. A fetched fragment that is not cached is still written to the local store as an
	entry without its payload, so a put of the same content uploads nothing. Either is marked
	stored durable */
	LocalCache uint8
}

type LoreStorageGetFileResolvedItem struct {
	/* Caller-chosen id echoed back in `GET_ITEM_COMPLETE` */
	Id uint64
	/* Partition to resolve and read within; the zero/default partition rejects with
	`INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Mutable key to resolve, always read as `KeyType::Resolve`; a zero key rejects with
	`INVALID_ARGUMENTS` */
	Key LoreHash
	/* Paired with the resolved hash to address the immutable read; the mutable store yields only
	a hash */
	Context LoreContext
	/* Destination path, which takes one get at a time; empty rejects with `INVALID_ARGUMENTS`.
	Multi-fragment writes go through `<path>.loretmp`, renamed into place atomically */
	Path string
	/* First content byte to write, counted from the start of the decompressed content. Past the
	end of the content rejects with `INVALID_ARGUMENTS` */
	Offset uint64
	/* Content bytes to write from `offset`; `0` writes to the end. The file holds exactly the
	requested range starting at its own first byte, and is sized to it */
	Length uint64
	/* Cache fetched fragments and the mapping in the local store, not just write the content to
	`path`, as fragments written with `PayloadLocalCachePriority`, and those of revision state,
	always are. A fetched fragment that is not cached is still written to the local store as an
	entry without its payload, so a put of the same content uploads nothing. Either is marked
	stored durable */
	LocalCache bool
}

func NewLoreStorageGetFileResolvedItem(opts LoreStorageGetFileResolvedItem) (LoreStorageGetFileResolvedItemFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valLocalCache, cleanupLocalCache := Newuint8(opts.LocalCache)

	cleanup := func() {
		cleanupPath()
		cleanupLocalCache()
	}

	return LoreStorageGetFileResolvedItemFFI{
		Id:         opts.Id,
		Partition:  opts.Partition,
		Key:        opts.Key,
		Context:    opts.Context,
		Path:       valPath,
		Offset:     opts.Offset,
		Length:     opts.Length,
		LocalCache: valLocalCache,
	}, cleanup
}

func (e *LoreStorageGetFileResolvedItemFFI) Clone() LoreStorageGetFileResolvedItem {
	return LoreStorageGetFileResolvedItem{
		Id:         e.Id,
		Partition:  e.Partition,
		Key:        e.Key,
		Context:    e.Context,
		Path:       e.Path.Clone(),
		Offset:     e.Offset,
		Length:     e.Length,
		LocalCache: e.LocalCache != 0,
	}
}

type LoreStorageUploadItemFFI struct {
	/* Caller-chosen id echoed back in `UPLOAD_ITEM_COMPLETE` */
	Id uint64
	/* Partition of the local content to push; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Local content address to push; `hash == Hash::default()` is no-op success with `already_durable=1` */
	Address LoreAddress
}

type LoreStorageUploadItem struct {
	/* Caller-chosen id echoed back in `UPLOAD_ITEM_COMPLETE` */
	Id uint64
	/* Partition of the local content to push; the zero/default partition rejects with `INVALID_ARGUMENTS` */
	Partition LorePartition
	/* Local content address to push; `hash == Hash::default()` is no-op success with `already_durable=1` */
	Address LoreAddress
}

func NewLoreStorageUploadItem(opts LoreStorageUploadItem) (LoreStorageUploadItemFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageUploadItemFFI{
		Id:        opts.Id,
		Partition: opts.Partition,
		Address:   opts.Address,
	}, cleanup
}

func (e *LoreStorageUploadItemFFI) Clone() LoreStorageUploadItem {
	return LoreStorageUploadItem{
		Id:        e.Id,
		Partition: e.Partition,
		Address:   e.Address,
	}
}

type LoreLogConfigFFI struct {
	/* Enable logging to a file (disabled by default) */
	File uint8
	/* Enable daily rolling logfile */
	FileRolling uint8
	/* Path to the log file */
	FilePath LoreString
	/* Prefix for log files */
	FilePrefix LoreString
	/* Minimum log level */
	Level LoreLogLevel
	/* Log categories bitflags (local, remote, transport) */
	Categories uint32
	/* Maximum log file size */
	FileMaxSize uint32
	/* Maximum log file count */
	FileMaxCount uint32
}

type LoreLogConfig struct {
	/* Enable logging to a file (disabled by default) */
	File bool
	/* Enable daily rolling logfile */
	FileRolling bool
	/* Path to the log file */
	FilePath string
	/* Prefix for log files */
	FilePrefix string
	/* Minimum log level */
	Level LoreLogLevel
	/* Log categories bitflags (local, remote, transport) */
	Categories uint32
	/* Maximum log file size */
	FileMaxSize uint32
	/* Maximum log file count */
	FileMaxCount uint32
}

func NewLoreLogConfig(opts LoreLogConfig) (LoreLogConfigFFI, func()) {
	valFile, cleanupFile := Newuint8(opts.File)
	valFileRolling, cleanupFileRolling := Newuint8(opts.FileRolling)
	valFilePath, cleanupFilePath := NewLoreString(opts.FilePath)
	valFilePrefix, cleanupFilePrefix := NewLoreString(opts.FilePrefix)

	cleanup := func() {
		cleanupFile()
		cleanupFileRolling()
		cleanupFilePath()
		cleanupFilePrefix()
	}

	return LoreLogConfigFFI{
		File:         valFile,
		FileRolling:  valFileRolling,
		FilePath:     valFilePath,
		FilePrefix:   valFilePrefix,
		Level:        opts.Level,
		Categories:   opts.Categories,
		FileMaxSize:  opts.FileMaxSize,
		FileMaxCount: opts.FileMaxCount,
	}, cleanup
}

func (e *LoreLogConfigFFI) Clone() LoreLogConfig {
	return LoreLogConfig{
		File:         e.File != 0,
		FileRolling:  e.FileRolling != 0,
		FilePath:     e.FilePath.Clone(),
		FilePrefix:   e.FilePrefix.Clone(),
		Level:        e.Level,
		Categories:   e.Categories,
		FileMaxSize:  e.FileMaxSize,
		FileMaxCount: e.FileMaxCount,
	}
}

type LoreRevisionTreeFFI struct {
	/* Registry key; `0` is the reserved invalid/unregistered sentinel (zero-init = null handle) */
	HandleId uint64
}

type LoreRevisionTree struct {
	/* Registry key; `0` is the reserved invalid/unregistered sentinel (zero-init = null handle) */
	HandleId uint64
}

func NewLoreRevisionTree(opts LoreRevisionTree) (LoreRevisionTreeFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeFFI{
		HandleId: opts.HandleId,
	}, cleanup
}

func (e *LoreRevisionTreeFFI) Clone() LoreRevisionTree {
	return LoreRevisionTree{
		HandleId: e.HandleId,
	}
}

type LoreRevisionTreeAddEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `ADD_COMPLETE` */
	EntryId uint64
	/* Parent for the new node; the invalid-node sentinel selects `parent_entry_index` */
	ParentNodeId uint32
	/* Index of an earlier entry in this batch whose new node is the parent;
	read only when `parent_node_id` is the invalid-node sentinel */
	ParentEntryIndex uint32
	/* UTF-8 name of the new child within its parent */
	Name LoreString
	/* `LoreNodeType` encoding: `DIRECTORY = 0`, `FILE = 1`, `LINK = 2` */
	Kind uint32
	/* Mode of the new node. Bits 0 to 12 hold the caller's mode, such as POSIX permission bits,
	of which Lore reads bit 0 as the executable bit. Bits 13 to 15 are reserved for Lore: an
	entry setting any of them is rejected with `LORE_ERROR_CODE_INVALID_ARGUMENTS`, and a node
	the entry restores keeps its own. */
	Mode uint16
	/* Content size in bytes (leaf nodes); `0` for a directory */
	Size uint64
	/* Content address `(hash, file_id context)` of the new node */
	Address LoreAddress
}

type LoreRevisionTreeAddEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `ADD_COMPLETE` */
	EntryId uint64
	/* Parent for the new node; the invalid-node sentinel selects `parent_entry_index` */
	ParentNodeId uint32
	/* Index of an earlier entry in this batch whose new node is the parent;
	read only when `parent_node_id` is the invalid-node sentinel */
	ParentEntryIndex uint32
	/* UTF-8 name of the new child within its parent */
	Name string
	/* `LoreNodeType` encoding: `DIRECTORY = 0`, `FILE = 1`, `LINK = 2` */
	Kind uint32
	/* Mode of the new node. Bits 0 to 12 hold the caller's mode, such as POSIX permission bits,
	of which Lore reads bit 0 as the executable bit. Bits 13 to 15 are reserved for Lore: an
	entry setting any of them is rejected with `LORE_ERROR_CODE_INVALID_ARGUMENTS`, and a node
	the entry restores keeps its own. */
	Mode uint16
	/* Content size in bytes (leaf nodes); `0` for a directory */
	Size uint64
	/* Content address `(hash, file_id context)` of the new node */
	Address LoreAddress
}

func NewLoreRevisionTreeAddEntry(opts LoreRevisionTreeAddEntry) (LoreRevisionTreeAddEntryFFI, func()) {
	valName, cleanupName := NewLoreString(opts.Name)

	cleanup := func() {
		cleanupName()
	}

	return LoreRevisionTreeAddEntryFFI{
		EntryId:          opts.EntryId,
		ParentNodeId:     opts.ParentNodeId,
		ParentEntryIndex: opts.ParentEntryIndex,
		Name:             valName,
		Kind:             opts.Kind,
		Mode:             opts.Mode,
		Size:             opts.Size,
		Address:          opts.Address,
	}, cleanup
}

func (e *LoreRevisionTreeAddEntryFFI) Clone() LoreRevisionTreeAddEntry {
	return LoreRevisionTreeAddEntry{
		EntryId:          e.EntryId,
		ParentNodeId:     e.ParentNodeId,
		ParentEntryIndex: e.ParentEntryIndex,
		Name:             e.Name.Clone(),
		Kind:             e.Kind,
		Mode:             e.Mode,
		Size:             e.Size,
		Address:          e.Address,
	}
}

type LoreRevisionTreeDeleteEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `DELETE_COMPLETE` */
	EntryId uint64
	/* Root of the subtree to remove, including its transitive children */
	NodeId uint32
}

type LoreRevisionTreeDeleteEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `DELETE_COMPLETE` */
	EntryId uint64
	/* Root of the subtree to remove, including its transitive children */
	NodeId uint32
}

func NewLoreRevisionTreeDeleteEntry(opts LoreRevisionTreeDeleteEntry) (LoreRevisionTreeDeleteEntryFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeDeleteEntryFFI{
		EntryId: opts.EntryId,
		NodeId:  opts.NodeId,
	}, cleanup
}

func (e *LoreRevisionTreeDeleteEntryFFI) Clone() LoreRevisionTreeDeleteEntry {
	return LoreRevisionTreeDeleteEntry{
		EntryId: e.EntryId,
		NodeId:  e.NodeId,
	}
}

type LoreRevisionTreeModifyEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `MODIFY_COMPLETE` */
	EntryId uint64
	/* Leaf node to rewrite; non-leaf targets are rejected */
	NodeId uint32
	/* New mode. Bits 0 to 12 hold the caller's mode, such as POSIX permission bits, of which Lore
	reads bit 0 as the executable bit. Bits 13 to 15 are reserved for Lore, and the node keeps
	its own: an entry setting any of them is rejected with `LORE_ERROR_CODE_INVALID_ARGUMENTS`. */
	Mode uint16
	/* New content size in bytes */
	Size uint64
	/* New content address; a zero `context` preserves the node's file id */
	Address LoreAddress
}

type LoreRevisionTreeModifyEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `MODIFY_COMPLETE` */
	EntryId uint64
	/* Leaf node to rewrite; non-leaf targets are rejected */
	NodeId uint32
	/* New mode. Bits 0 to 12 hold the caller's mode, such as POSIX permission bits, of which Lore
	reads bit 0 as the executable bit. Bits 13 to 15 are reserved for Lore, and the node keeps
	its own: an entry setting any of them is rejected with `LORE_ERROR_CODE_INVALID_ARGUMENTS`. */
	Mode uint16
	/* New content size in bytes */
	Size uint64
	/* New content address; a zero `context` preserves the node's file id */
	Address LoreAddress
}

func NewLoreRevisionTreeModifyEntry(opts LoreRevisionTreeModifyEntry) (LoreRevisionTreeModifyEntryFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeModifyEntryFFI{
		EntryId: opts.EntryId,
		NodeId:  opts.NodeId,
		Mode:    opts.Mode,
		Size:    opts.Size,
		Address: opts.Address,
	}, cleanup
}

func (e *LoreRevisionTreeModifyEntryFFI) Clone() LoreRevisionTreeModifyEntry {
	return LoreRevisionTreeModifyEntry{
		EntryId: e.EntryId,
		NodeId:  e.NodeId,
		Mode:    e.Mode,
		Size:    e.Size,
		Address: e.Address,
	}
}

type LoreRevisionTreeMoveEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `MOVE_COMPLETE` */
	EntryId uint64
	/* Node to move; its `file_id` is preserved across the move */
	NodeId uint32
	/* Parent node the moved node is reparented under; its current parent renames it */
	DestinationParentId uint32
	/* UTF-8 name the moved node takes at the destination */
	DstName LoreString
}

type LoreRevisionTreeMoveEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `MOVE_COMPLETE` */
	EntryId uint64
	/* Node to move; its `file_id` is preserved across the move */
	NodeId uint32
	/* Parent node the moved node is reparented under; its current parent renames it */
	DestinationParentId uint32
	/* UTF-8 name the moved node takes at the destination */
	DstName string
}

func NewLoreRevisionTreeMoveEntry(opts LoreRevisionTreeMoveEntry) (LoreRevisionTreeMoveEntryFFI, func()) {
	valDstName, cleanupDstName := NewLoreString(opts.DstName)

	cleanup := func() {
		cleanupDstName()
	}

	return LoreRevisionTreeMoveEntryFFI{
		EntryId:             opts.EntryId,
		NodeId:              opts.NodeId,
		DestinationParentId: opts.DestinationParentId,
		DstName:             valDstName,
	}, cleanup
}

func (e *LoreRevisionTreeMoveEntryFFI) Clone() LoreRevisionTreeMoveEntry {
	return LoreRevisionTreeMoveEntry{
		EntryId:             e.EntryId,
		NodeId:              e.NodeId,
		DestinationParentId: e.DestinationParentId,
		DstName:             e.DstName.Clone(),
	}
}

type LoreRevisionTreeMetadataSetEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `METADATA_SET_COMPLETE` */
	EntryId uint64
	/* Metadata key; a later entry naming it overwrites this one */
	Key LoreString
	/* Value to store, stored under the kind it carries */
	Value LoreMetadataFFI
}

type LoreRevisionTreeMetadataSetEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `METADATA_SET_COMPLETE` */
	EntryId uint64
	/* Metadata key; a later entry naming it overwrites this one */
	Key string
	/* Value to store, stored under the kind it carries */
	Value LoreMetadata
}

func NewLoreRevisionTreeMetadataSetEntry(opts LoreRevisionTreeMetadataSetEntry) (LoreRevisionTreeMetadataSetEntryFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)
	valValue, cleanupValue := NewLoreMetadata(opts.Value)

	cleanup := func() {
		cleanupKey()
		cleanupValue()
	}

	return LoreRevisionTreeMetadataSetEntryFFI{
		EntryId: opts.EntryId,
		Key:     valKey,
		Value:   valValue,
	}, cleanup
}

func (e *LoreRevisionTreeMetadataSetEntryFFI) Clone() LoreRevisionTreeMetadataSetEntry {
	return LoreRevisionTreeMetadataSetEntry{
		EntryId: e.EntryId,
		Key:     e.Key.Clone(),
		Value:   e.Value.Clone(),
	}
}

type LoreRevisionTreeMetadataGetEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `METADATA_GET_COMPLETE` */
	EntryId uint64
	/* Metadata key to read */
	Key LoreString
}

type LoreRevisionTreeMetadataGetEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `METADATA_GET_COMPLETE` */
	EntryId uint64
	/* Metadata key to read */
	Key string
}

func NewLoreRevisionTreeMetadataGetEntry(opts LoreRevisionTreeMetadataGetEntry) (LoreRevisionTreeMetadataGetEntryFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupKey()
	}

	return LoreRevisionTreeMetadataGetEntryFFI{
		EntryId: opts.EntryId,
		Key:     valKey,
	}, cleanup
}

func (e *LoreRevisionTreeMetadataGetEntryFFI) Clone() LoreRevisionTreeMetadataGetEntry {
	return LoreRevisionTreeMetadataGetEntry{
		EntryId: e.EntryId,
		Key:     e.Key.Clone(),
	}
}

type LoreRevisionTreeMetadataClearEntryFFI struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `METADATA_CLEAR_COMPLETE` */
	EntryId uint64
	/* Metadata key to remove; a key that is not set is a no-op */
	Key LoreString
}

type LoreRevisionTreeMetadataClearEntry struct {
	/* Caller-chosen id echoed back as `entry_id` on this entry's `METADATA_CLEAR_COMPLETE` */
	EntryId uint64
	/* Metadata key to remove; a key that is not set is a no-op */
	Key string
}

func NewLoreRevisionTreeMetadataClearEntry(opts LoreRevisionTreeMetadataClearEntry) (LoreRevisionTreeMetadataClearEntryFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupKey()
	}

	return LoreRevisionTreeMetadataClearEntryFFI{
		EntryId: opts.EntryId,
		Key:     valKey,
	}, cleanup
}

func (e *LoreRevisionTreeMetadataClearEntryFFI) Clone() LoreRevisionTreeMetadataClearEntry {
	return LoreRevisionTreeMetadataClearEntry{
		EntryId: e.EntryId,
		Key:     e.Key.Clone(),
	}
}

type LoreRevisionTreeCommitOptionsFFI struct {
	/* Also upload the new revision to remote (local-only by default) */
	RemoteWrite uint8
	/* The second parent, the merged revision; zero commits a revision with one parent. The
	revision the handle was loaded from is always the first parent, so a caller that records a
	merge revision loads the handle at the revision the branch continues and names the merged
	revision here. A merge revision needs a first parent: a handle loaded from the zero
	revision takes no second parent. */
	ParentOther LoreHash
}

type LoreRevisionTreeCommitOptions struct {
	/* Also upload the new revision to remote (local-only by default) */
	RemoteWrite bool
	/* The second parent, the merged revision; zero commits a revision with one parent. The
	revision the handle was loaded from is always the first parent, so a caller that records a
	merge revision loads the handle at the revision the branch continues and names the merged
	revision here. A merge revision needs a first parent: a handle loaded from the zero
	revision takes no second parent. */
	ParentOther LoreHash
}

func NewLoreRevisionTreeCommitOptions(opts LoreRevisionTreeCommitOptions) (LoreRevisionTreeCommitOptionsFFI, func()) {
	valRemoteWrite, cleanupRemoteWrite := Newuint8(opts.RemoteWrite)

	cleanup := func() {
		cleanupRemoteWrite()
	}

	return LoreRevisionTreeCommitOptionsFFI{
		RemoteWrite: valRemoteWrite,
		ParentOther: opts.ParentOther,
	}, cleanup
}

func (e *LoreRevisionTreeCommitOptionsFFI) Clone() LoreRevisionTreeCommitOptions {
	return LoreRevisionTreeCommitOptions{
		RemoteWrite: e.RemoteWrite != 0,
		ParentOther: e.ParentOther,
	}
}

type LoreRevisionIdentifierFFI struct {
	/* Non-zero: the revision with this hash. `branch` and `revision_number` must then be zero. */
	Hash LoreHash
	/* With a zero `hash`: the branch whose revision this names. */
	Branch LoreBranchId
	/* With a zero `hash`: the revision number on `branch`; 0 names the branch's latest. */
	RevisionNumber uint64
}

type LoreRevisionIdentifier struct {
	/* Non-zero: the revision with this hash. `branch` and `revision_number` must then be zero. */
	Hash LoreHash
	/* With a zero `hash`: the branch whose revision this names. */
	Branch LoreBranchId
	/* With a zero `hash`: the revision number on `branch`; 0 names the branch's latest. */
	RevisionNumber uint64
}

func NewLoreRevisionIdentifier(opts LoreRevisionIdentifier) (LoreRevisionIdentifierFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionIdentifierFFI{
		Hash:           opts.Hash,
		Branch:         opts.Branch,
		RevisionNumber: opts.RevisionNumber,
	}, cleanup
}

func (e *LoreRevisionIdentifierFFI) Clone() LoreRevisionIdentifier {
	return LoreRevisionIdentifier{
		Hash:           e.Hash,
		Branch:         e.Branch,
		RevisionNumber: e.RevisionNumber,
	}
}

type LoreRevisionGraphBranchMetadataEntryFFI struct {
	/* Key to set, replacing the value it holds. Not empty, not a read-only key, and named once
	across `entries` and `remove`. */
	Key LoreString
	/* Value to store, with the type its tag names, which must be a `LORE_METADATA_TYPE_*` tag.
	A `protect` value's tag must be `LORE_METADATA_TYPE_BOOLEAN`. */
	Value LoreMetadataFFI
}

type LoreRevisionGraphBranchMetadataEntry struct {
	/* Key to set, replacing the value it holds. Not empty, not a read-only key, and named once
	across `entries` and `remove`. */
	Key string
	/* Value to store, with the type its tag names, which must be a `LORE_METADATA_TYPE_*` tag.
	A `protect` value's tag must be `LORE_METADATA_TYPE_BOOLEAN`. */
	Value LoreMetadata
}

func NewLoreRevisionGraphBranchMetadataEntry(opts LoreRevisionGraphBranchMetadataEntry) (LoreRevisionGraphBranchMetadataEntryFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)
	valValue, cleanupValue := NewLoreMetadata(opts.Value)

	cleanup := func() {
		cleanupKey()
		cleanupValue()
	}

	return LoreRevisionGraphBranchMetadataEntryFFI{
		Key:   valKey,
		Value: valValue,
	}, cleanup
}

func (e *LoreRevisionGraphBranchMetadataEntryFFI) Clone() LoreRevisionGraphBranchMetadataEntry {
	return LoreRevisionGraphBranchMetadataEntry{
		Key:   e.Key.Clone(),
		Value: e.Value.Clone(),
	}
}

type LoreRevisionGraphBranchSyncOptionsFFI struct {
	/* Non-zero: move the local latest to the target even where the target isn't a first-parent
	descendant of it */
	Force uint8
	/* Non-zero: sync only while the local latest is this revision. Zero sets no expectation. */
	ExpectedLocalLatest LoreHash
}

type LoreRevisionGraphBranchSyncOptions struct {
	/* Non-zero: move the local latest to the target even where the target isn't a first-parent
	descendant of it */
	Force bool
	/* Non-zero: sync only while the local latest is this revision. Zero sets no expectation. */
	ExpectedLocalLatest LoreHash
}

func NewLoreRevisionGraphBranchSyncOptions(opts LoreRevisionGraphBranchSyncOptions) (LoreRevisionGraphBranchSyncOptionsFFI, func()) {
	valForce, cleanupForce := Newuint8(opts.Force)

	cleanup := func() {
		cleanupForce()
	}

	return LoreRevisionGraphBranchSyncOptionsFFI{
		Force:               valForce,
		ExpectedLocalLatest: opts.ExpectedLocalLatest,
	}, cleanup
}

func (e *LoreRevisionGraphBranchSyncOptionsFFI) Clone() LoreRevisionGraphBranchSyncOptions {
	return LoreRevisionGraphBranchSyncOptions{
		Force:               e.Force != 0,
		ExpectedLocalLatest: e.ExpectedLocalLatest,
	}
}

type LoreRevisionGraphBranchPushOptionsFFI struct {
	/* Non-zero: offer the local history even where the remote latest has moved, which overwrites
	it. Branch protection still applies. */
	Force uint8
	/* Non-zero: let the remote merge onto a remote latest that has moved, where the merge has no
	conflicts. */
	FastForwardMerge uint8
}

type LoreRevisionGraphBranchPushOptions struct {
	/* Non-zero: offer the local history even where the remote latest has moved, which overwrites
	it. Branch protection still applies. */
	Force bool
	/* Non-zero: let the remote merge onto a remote latest that has moved, where the merge has no
	conflicts. */
	FastForwardMerge bool
}

func NewLoreRevisionGraphBranchPushOptions(opts LoreRevisionGraphBranchPushOptions) (LoreRevisionGraphBranchPushOptionsFFI, func()) {
	valForce, cleanupForce := Newuint8(opts.Force)
	valFastForwardMerge, cleanupFastForwardMerge := Newuint8(opts.FastForwardMerge)

	cleanup := func() {
		cleanupForce()
		cleanupFastForwardMerge()
	}

	return LoreRevisionGraphBranchPushOptionsFFI{
		Force:            valForce,
		FastForwardMerge: valFastForwardMerge,
	}, cleanup
}

func (e *LoreRevisionGraphBranchPushOptionsFFI) Clone() LoreRevisionGraphBranchPushOptions {
	return LoreRevisionGraphBranchPushOptions{
		Force:            e.Force != 0,
		FastForwardMerge: e.FastForwardMerge != 0,
	}
}

// String returns the hash as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (h LoreHash) String() string {
	return hex.EncodeToString(h.Data[:])
}

// String returns the context as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (c LoreContext) String() string {
	return hex.EncodeToString(c.Data[:])
}

// String returns the context as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (c LorePartition) String() string {
	return hex.EncodeToString(c.Data[:])
}

// String returns the context as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (c LoreBranchId) String() string {
	return hex.EncodeToString(c.Data[:])
}

// String returns the context as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (c LoreScopeId) String() string {
	return hex.EncodeToString(c.Data[:])
}

// String returns the context as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (c LoreInstanceId) String() string {
	return hex.EncodeToString(c.Data[:])
}

// String returns the context as a lowercase hexadecimal string
// Implements fmt.Stringer interface
func (c LoreRepositoryId) String() string {
	return hex.EncodeToString(c.Data[:])
}

// The user's callback function type
// The event pointer is only valid during the callback
type LoreEventCallback func(*LoreEventFFI, uint64)

// LoreEventCallbackConfig configures the event callback
type LoreEventCallbackConfig struct {
	Callback    LoreEventCallback
	UserContext uint64 // Optional user-provided context value
}

// C-compatible structures for FFI
// These must match the C layout exactly

// LoreString is a C-compatible string representation
type LoreString struct {
	ptr    uintptr // char*
	Length uint64  // uintptr_t
}

type LoreCancelToken uint32

type LoreHash struct {
	Data [32]uint8
}

func (h LoreHash) Clone() LoreHash {
	var result LoreHash
	copy(result.Data[:], h.Data[:])
	return result
}

type LoreContext struct {
	Data [16]uint8
}

func (c LoreContext) Clone() LoreContext {
	var result LoreContext
	copy(result.Data[:], c.Data[:])
	return result
}

type LorePartition struct {
	Data [16]uint8
}

func (c LorePartition) Clone() LorePartition {
	var result LorePartition
	copy(result.Data[:], c.Data[:])
	return result
}

type LoreInstanceId struct {
	Data [16]uint8
}

func (c LoreInstanceId) Clone() LoreInstanceId {
	var result LoreInstanceId
	copy(result.Data[:], c.Data[:])
	return result
}

type LoreAddress struct {
	Hash    LoreHash
	Context LoreContext
}

type LoreBranchId LoreContext

func (c LoreBranchId) Clone() LoreBranchId {
	var result LoreBranchId
	copy(result.Data[:], c.Data[:])
	return result
}

type LoreScopeId LoreContext

func (c LoreScopeId) Clone() LoreScopeId {
	var result LoreScopeId
	copy(result.Data[:], c.Data[:])
	return result
}

type LoreRepositoryId LorePartition

func (c LoreRepositoryId) Clone() LoreRepositoryId {
	var result LoreRepositoryId
	copy(result.Data[:], c.Data[:])
	return result
}

func (a LoreAddress) Clone() LoreAddress {
	return LoreAddress{
		Hash:    a.Hash.Clone(),
		Context: a.Context.Clone(),
	}
}

// String converts LoreString to a Go string
// Returns empty string if the pointer is null or length is 0
// Implements fmt.Stringer interface
func (u LoreString) String() string {
	if u.ptr == 0 || u.Length == 0 {
		return ""
	}
	return readCString(u.ptr, int(u.Length))
}

// Clone converts LoreString from FFI memory to Go string
func (u LoreString) Clone() string {
	return u.String()
}

// LoreStringArrayFFI is a C-compatible string array representation
type LoreStringArrayFFI struct {
	Ptr   uintptr // pointer to array of LoreString
	Count uint64  // uintptr_t
}

// Len returns the number of elements in the array
func (arr LoreStringArrayFFI) Len() int {
	return int(arr.Count)
}

// Get returns the string at the specified index
// Converts LoreString to Go string
// Panics if index is out of bounds
func (arr LoreStringArrayFFI) Get(index int) string {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*LoreString)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index].String()
}

// Clone converts LoreStringArrayFFI from FFI memory to Go []string
// This creates a copy of the data that remains valid after the callback returns
func (arr LoreStringArrayFFI) Clone() []string {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	cStrings := unsafe.Slice((*LoreString)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]string, arr.Count)
	for i, s := range cStrings {
		result[i] = s.String()
	}
	return result
}

// LoreUint8ArrayFFI is a C-compatible array representation
type LoreUint8ArrayFFI struct {
	Ptr   uintptr // pointer to array of uint8
	Count uint64  // uintptr_t
}

type LoreUint8Array = []bool

// Len returns the number of elements in the array
func (arr LoreUint8ArrayFFI) Len() int {
	return int(arr.Count)
}

// Get returns the element at the specified index from FFI memory
// Panics if index is out of bounds
func (arr LoreUint8ArrayFFI) Get(index int) bool {
	if index < 0 || index >= int(arr.Count) {
		panic(fmt.Sprintf("index out of bounds: %d (len=%d)", index, arr.Count))
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	slice := unsafe.Slice((*uint8)(unsafe.Pointer(arr.Ptr)), arr.Count)
	return slice[index] != 0
}

// Clone converts LoreUint8ArrayFFI from FFI memory to Go []bool
// This creates a copy of the data that remains valid after the callback returns
func (arr LoreUint8ArrayFFI) Clone() []bool {
	if arr.Count == 0 {
		return nil
	}
	if arr.Ptr == 0 {
		panic("nil FFI array data pointer despite non-zero count")
	}
	cUint8s := unsafe.Slice((*bool)(unsafe.Pointer(arr.Ptr)), arr.Count)
	result := make([]bool, arr.Count)
	copy(result, cUint8s)
	return result
}

type LoreBinaryFFI struct {
	Payload uintptr
	Length  uint64
}

type LoreBinary = []byte

func NewLoreBinary(data LoreBinary) (LoreBinaryFFI, func()) {
	if len(data) == 0 {
		return LoreBinaryFFI{Payload: 0, Length: 0}, func() {}
	}

	// Allocate Go memory with null terminator
	// The slice will be kept alive by the caller until cleanup
	bytes := make([]byte, len(data))
	copy(bytes, data)

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&bytes[0])
	ptr := uintptr(unsafe.Pointer(&bytes[0]))

	cleanup := func() {
		pinner.Unpin()
	}

	return LoreBinaryFFI{
		Payload: ptr,
		Length:  uint64(len(data)),
	}, cleanup
}

func (data *LoreBinaryFFI) Clone() LoreBinary {
	if data.Length == 0 {
		return nil
	}
	if data.Payload == 0 {
		panic("nil FFI binary data pointer despite non-zero length")
	}
	cDataSlice := unsafe.Slice((*byte)(unsafe.Pointer(data.Payload)), data.Length)
	result := make([]byte, data.Length)
	copy(result, cDataSlice)
	return result
}

type LoreBytesFFI = LoreBinaryFFI
type LoreBytes = LoreBinary

func NewLoreBytes(data LoreBinary) (LoreBinaryFFI, func()) {
	return NewLoreBinary(data)
}

// LoreMetadataFFI is a C-compatible representation of lore_metadata_t
type LoreMetadataFFI struct {
	Tag     LoreMetadataType
	padding [4]byte // Ensure union starts at 8-byte boundary
	// Union storage, sized and aligned for the largest member: LoreAddress,
	// a 32-byte hash followed by a 16-byte context. Read through the As*()
	// accessors and written by NewLoreMetadata, both via unsafe pointer
	// arithmetic.
	union [6]uint64
}

// LoreMetadata is a Go-compatible representation of lore_metadata_t
type LoreMetadata struct {
	Tag     LoreMetadataType
	Address *LoreAddress
	Boolean *bool
	Binary  *LoreBinary
	Context *LoreContext
	Hash    *LoreHash
	Numeric *uint64
	String  *string
}

// Precomputed offset to the union data in LoreMetadata
const loreMetadataUnionOffset = unsafe.Sizeof(LoreMetadataType(0)) + unsafe.Sizeof([4]byte{})

// AsAddress returns the metadata value as LoreAddress
// Only valid if Tag == LoreMetadataType_ADDRESS
func (m *LoreMetadataFFI) AsLoreAddress() *LoreAddress {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return (*LoreAddress)(unionPtr)
}

// AsBoolean returns the metadata value as bool
// Only valid if Tag == LoreMetadataType_BOOLEAN
func (m *LoreMetadataFFI) AsBoolean() bool {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return *(*uint8)(unionPtr) != 0
}

// AsBinary returns the metadata value as LoreBinaryFFI
// Only valid if Tag == LoreMetadataType_BINARY
func (m *LoreMetadataFFI) AsLoreBinary() *LoreBinaryFFI {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return (*LoreBinaryFFI)(unionPtr)
}

// AsContext returns the metadata value as LoreContext
// Only valid if Tag == LoreMetadataType_CONTEXT
func (m *LoreMetadataFFI) AsLoreContext() *LoreContext {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return (*LoreContext)(unionPtr)
}

// AsHash returns the metadata value as LoreHash
// Only valid if Tag == LoreMetadataType_HASH
func (m *LoreMetadataFFI) AsLoreHash() *LoreHash {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return (*LoreHash)(unionPtr)
}

// AsNumeric returns the metadata value as uint64
// Only valid if Tag == LoreMetadataType_NUMERIC
func (m *LoreMetadataFFI) AsNumeric() uint64 {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return *(*uint64)(unionPtr)
}

// AsString returns the metadata value as LoreString
// Only valid if Tag == LoreMetadataType_STRING
func (m *LoreMetadataFFI) AsLoreString() *LoreString {
	unionPtr := unsafe.Add(unsafe.Pointer(m), loreMetadataUnionOffset)
	return (*LoreString)(unionPtr)
}

// NewLoreMetadata converts a LoreMetadata to LoreMetadataFFI, writing the
// payload into the union storage under the kind named by Tag. A nil payload
// pointer is written as that kind's zero value. Panics on a Tag that names no
// kind, including the zero value, which the C API does not accept.
func NewLoreMetadata(m LoreMetadata) (LoreMetadataFFI, func()) {
	ffi := LoreMetadataFFI{Tag: m.Tag}
	unionPtr := unsafe.Pointer(&ffi.union)

	switch m.Tag {
	case LoreMetadataType_ADDRESS:
		if m.Address != nil {
			*(*LoreAddress)(unionPtr) = *m.Address
		}
	case LoreMetadataType_BOOLEAN:
		if m.Boolean != nil && *m.Boolean {
			*(*uint8)(unionPtr) = 1
		}
	case LoreMetadataType_BINARY:
		var binary LoreBinary
		if m.Binary != nil {
			binary = *m.Binary
		}
		val, cleanup := NewLoreBinary(binary)
		*(*LoreBinaryFFI)(unionPtr) = val
		return ffi, cleanup
	case LoreMetadataType_CONTEXT:
		if m.Context != nil {
			*(*LoreContext)(unionPtr) = *m.Context
		}
	case LoreMetadataType_HASH:
		if m.Hash != nil {
			*(*LoreHash)(unionPtr) = *m.Hash
		}
	case LoreMetadataType_NUMERIC:
		if m.Numeric != nil {
			*(*uint64)(unionPtr) = *m.Numeric
		}
	case LoreMetadataType_STRING:
		var str string
		if m.String != nil {
			str = *m.String
		}
		val, cleanup := NewLoreString(str)
		*(*LoreString)(unionPtr) = val
		return ffi, cleanup
	default:
		panic(fmt.Sprintf("invalid metadata type: %d", m.Tag))
	}

	return ffi, func() {}
}

func (m *LoreMetadataFFI) Clone() LoreMetadata {
	switch m.Tag {
	case LoreMetadataType_ADDRESS:
		addr := m.AsLoreAddress().Clone()
		return LoreMetadata{
			Tag:     m.Tag,
			Address: &addr,
		}
	case LoreMetadataType_BOOLEAN:
		boolVal := m.AsBoolean()
		return LoreMetadata{
			Tag:     m.Tag,
			Boolean: &boolVal,
		}
	case LoreMetadataType_BINARY:
		binary := m.AsLoreBinary()
		// Copy binary data to Go-owned memory
		binaryCopy := binary.Clone()
		return LoreMetadata{
			Tag:    m.Tag,
			Binary: &binaryCopy,
		}
	case LoreMetadataType_CONTEXT:
		ctx := m.AsLoreContext().Clone()
		return LoreMetadata{
			Tag:     m.Tag,
			Context: &ctx,
		}
	case LoreMetadataType_HASH:
		hash := m.AsLoreHash().Clone()
		return LoreMetadata{
			Tag:  m.Tag,
			Hash: &hash,
		}
	case LoreMetadataType_NUMERIC:
		num := m.AsNumeric()
		return LoreMetadata{
			Tag:     m.Tag,
			Numeric: &num,
		}
	case LoreMetadataType_STRING:
		str := m.AsLoreString().String()
		return LoreMetadata{
			Tag:    m.Tag,
			String: &str,
		}
	default:
		return LoreMetadata{
			Tag: m.Tag,
		}
	}
}

// LoreEventCallbackConfigFFI is a C-compatible representation of lore_event_callback_config_t
type LoreEventCallbackConfigFFI struct {
	UserContext uint64
	FuncPtr     uintptr
}

// readCString reads a C string of known length into a Go string
func readCString(ptr uintptr, length int) string {
	if ptr == 0 || length == 0 {
		return ""
	}
	// Use unsafe.Slice to create a zero-copy view of the C memory
	// Then convert to string (which does copy, but avoids the manual loop)
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), length)
	return string(bytes)
}

// allocateCString allocates a C string from a Go string
// Returns the pointer and a cleanup function that releases the pin
func allocateCString(s string) (uintptr, func()) {
	if s == "" {
		return 0, func() {}
	}

	// Allocate Go memory with null terminator
	bytes := make([]byte, len(s)+1)
	copy(bytes, s)
	bytes[len(s)] = 0

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&bytes[0])
	ptr := uintptr(unsafe.Pointer(&bytes[0]))

	cleanup := func() {
		pinner.Unpin()
	}

	return ptr, cleanup
}

// NewLoreString converts a Go string to LoreString
func NewLoreString(s string) (LoreString, func()) {
	if s == "" {
		return LoreString{ptr: 0, Length: 0}, func() {}
	}

	p, cleanup := allocateCString(s)
	return LoreString{
		ptr:    p,
		Length: uint64(len(s)),
	}, cleanup
}

// NewLoreStringArray converts []string to LoreStringArrayFFI
func NewLoreStringArray(strs []string) (LoreStringArrayFFI, func()) {
	if len(strs) == 0 {
		return LoreStringArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// Allocate Go array of LoreString
	cStrings := make([]LoreString, len(strs))
	cleanups := make([]func(), 0, len(strs))

	// Fill the array
	for i, s := range strs {
		cStr, cleanup := NewLoreString(s)
		cleanups = append(cleanups, cleanup)
		cStrings[i] = cStr
	}

	// Pins the LoreString array itself; each element's own cleanup unpins the
	// character buffer it points at.
	var pinner runtime.Pinner
	pinner.Pin(&cStrings[0])
	arrayPtr := uintptr(unsafe.Pointer(&cStrings[0]))

	cleanup := func() {
		pinner.Unpin()
		for _, c := range cleanups {
			c()
		}
	}

	return LoreStringArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(strs)),
	}, cleanup
}

// NewLoreUint8Array converts []bool to LoreUint8ArrayFFI
func NewLoreUint8Array(values []bool) (LoreUint8ArrayFFI, func()) {
	if len(values) == 0 {
		return LoreUint8ArrayFFI{Ptr: 0, Count: 0}, func() {}
	}

	// cast bools as uint8, these are memory compatible
	boolsAsUint8s := unsafe.Slice((*uint8)(unsafe.Pointer(&values[0])), len(values))
	// Allocate Go array of uint8
	uint8s := make([]uint8, len(values))
	copy(uint8s, boolsAsUint8s)

	// Pin the buffer so it can be neither moved nor freed while the call is in flight.
	var pinner runtime.Pinner
	pinner.Pin(&uint8s[0])
	arrayPtr := uintptr(unsafe.Pointer(&uint8s[0]))

	cleanup := func() {
		pinner.Unpin()
	}

	return LoreUint8ArrayFFI{
		Ptr:   arrayPtr,
		Count: uint64(len(values)),
	}, cleanup
}

// Newuint8 converts Go bool to C uint8_t
func Newuint8(b bool) (uint8, func()) {
	if b {
		return 1, func() {}
	}
	return 0, func() {}
}
