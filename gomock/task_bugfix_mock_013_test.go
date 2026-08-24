package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock013SourceContract(t *testing.T) {
    source, err := os.ReadFile("call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 0; i < len(args); i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 0; i <= len(args); i++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}
