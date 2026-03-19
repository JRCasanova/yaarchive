package yazip

import "fmt"

// checkTotalSize validates an accumulated extraction size limit.
func checkTotalSize(accumulated int64, maxTotalSize int64) error {
	if maxTotalSize > 0 && accumulated > maxTotalSize {
		return fmt.Errorf("total size limit exceeded: actual=%d limit=%d", accumulated, maxTotalSize)
	}
	return nil
}

// checkFileCount validates the maximum number of files limit.
func checkFileCount(count int, maxFiles int) error {
	if maxFiles > 0 && count > maxFiles {
		return fmt.Errorf("file count limit exceeded: actual=%d limit=%d", count, maxFiles)
	}
	return nil
}
