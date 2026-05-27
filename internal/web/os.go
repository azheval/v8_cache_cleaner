package web

import "os"

func osRemoveAllImpl(path string) error {
	return os.RemoveAll(path)
}
