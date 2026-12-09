//go:build linux && !android

package icu

import (
	"strconv"

	"github.com/ebitengine/purego"
)

// ICU's sonames and symbols carry its major version (libicuuc.so.74,
// ubrk_open_74) unless it was built without renaming, so load tries the
// majors from newest to oldest.
const newestMajor, oldestMajor = 99, 50

func load() bool {
	lib, major := openLibrary()
	if lib == 0 {
		return false
	}
	suffix, ok := symbolSuffix(lib, major)
	if !ok {
		return false
	}
	for _, f := range []struct {
		fn   any
		name string
	}{
		{&ubrkOpen, "ubrk_open"},
		{&ubrkClose, "ubrk_close"},
		{&ubrkFirst, "ubrk_first"},
		{&ubrkNext, "ubrk_next"},
		{&ubrkFollowing, "ubrk_following"},
		{&ubrkPreceding, "ubrk_preceding"},
	} {
		sym, err := purego.Dlsym(lib, f.name+suffix)
		if err != nil {
			return false
		}
		purego.RegisterFunc(f.fn, sym)
	}
	return true
}

// openLibrary opens libicuuc by its unversioned name, which a development
// package or LD_LIBRARY_PATH may give, or else by the first major found.
func openLibrary() (lib uintptr, major int) {
	const mode = purego.RTLD_NOW | purego.RTLD_LOCAL
	if lib, err := purego.Dlopen("libicuuc.so", mode); err == nil {
		return lib, 0
	}
	for m := newestMajor; m >= oldestMajor; m-- {
		if lib, err := purego.Dlopen("libicuuc.so."+strconv.Itoa(m), mode); err == nil {
			return lib, m
		}
	}
	return 0, 0
}

// symbolSuffix finds the version suffix of lib's symbols: none, the major
// lib was opened by, or, for the unversioned name, the first major found.
func symbolSuffix(lib uintptr, major int) (string, bool) {
	if _, err := purego.Dlsym(lib, "ubrk_open"); err == nil {
		return "", true
	}
	if major != 0 {
		suffix := "_" + strconv.Itoa(major)
		_, err := purego.Dlsym(lib, "ubrk_open"+suffix)
		return suffix, err == nil
	}
	for m := newestMajor; m >= oldestMajor; m-- {
		suffix := "_" + strconv.Itoa(m)
		if _, err := purego.Dlsym(lib, "ubrk_open"+suffix); err == nil {
			return suffix, true
		}
	}
	return "", false
}
