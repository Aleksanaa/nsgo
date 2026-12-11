//go:build android

package cloud

func platformGet(key string) ([]byte, error)           { return androidGet(key) }
func platformSet(key string, value []byte) error       { return androidSet(key, value) }
func platformDelete(key string) error                  { return androidDelete(key) }
func platformKeys() ([]string, error)                  { return androidKeys() }
func platformReadFile(name string) ([]byte, error)     { return androidReadFile(name) }
func platformWriteFile(name string, data []byte) error { return androidWriteFile(name, data) }
func platformDeleteFile(name string) error             { return androidDeleteFile(name) }
func platformListFiles() ([]string, error)             { return androidListFiles() }
func platformWatchChanges(fn func(ChangeEvent)) func() { return androidWatchChanges(fn) }
func platformOnConflict(fn func(Conflict)) func()      { return androidOnConflict(fn) }
