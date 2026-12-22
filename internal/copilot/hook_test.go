package copilot

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestPatchPaths(t *testing.T) {
	args, err := json.Marshal("*** Begin Patch\r\n*** Add File: other.txt\r\n+x\r\n*** Update File: old.ts\r\n*** Move to: backend/new name.ts\r\n@@\r\n-1\r\n+2\r\n*** Delete File: gone.ts\r\n*** End Patch\r\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"other.txt", "old.ts", "backend/new name.ts", "gone.ts"}
	if got := toolPaths(args); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
