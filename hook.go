package patcher

import (
	"encoding/binary"
	"reflect"
	"syscall"
	"unsafe"
)

func hook(originalFn, targetFn any) {
	originalPtr := reflect.ValueOf(originalFn).Pointer()
	targetPtr := reflect.ValueOf(targetFn).Pointer()
	diffPtr := targetPtr - (originalPtr + 5)

	b := unsafe.Slice((*byte)(unsafe.Pointer(originalPtr)), 5)

	mprotect(originalPtr, len(b), syscall.PROT_READ|syscall.PROT_WRITE|syscall.PROT_EXEC)
	b[0] = 0xE9 // JMP shortly
	binary.LittleEndian.PutUint32(b[1:], uint32(diffPtr))
	mprotect(originalPtr, len(b), syscall.PROT_READ|syscall.PROT_EXEC)
}

func mprotect(addr uintptr, length int, flags int) error {
	pageSize := syscall.Getpagesize()
	// Round address down to page boundary.
	pageStart := addr &^ (uintptr(syscall.Getpagesize()) - 1)
	// Round up to cover complete pages.
	regionSize := (int(addr-pageStart) + length + pageSize - 1) &^ (pageSize - 1)
	region := unsafe.Slice((*byte)(unsafe.Pointer(pageStart)), regionSize)
	return syscall.Mprotect(region, flags)
}
