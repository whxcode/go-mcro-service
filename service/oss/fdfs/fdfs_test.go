package fdfs

import (
	"sync"
	"testing"
)

func TestUploadFile(t *testing.T) {
	var f1, f2 string
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		f1, _ = UploadFile("../test.jpg")
	}()

	go func() {
		defer wg.Done()
		f2, _ = UploadFile("../test.jpg")
	}()

	wg.Wait()

	if f1 != f2 {
		t.Errorf("Expected different file IDs, got the same: %s", f1)
	}

	t.Logf("File IDs: %s, %s", f1, f2)
}
