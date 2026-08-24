package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock011SourceContract(t *testing.T) {
    source, err := os.ReadFile("call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "} else if got == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "} else if got != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
