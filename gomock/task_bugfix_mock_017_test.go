package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock017SourceContract(t *testing.T) {
    source, err := os.ReadFile("call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "calls[i].After(calls[i-1])") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "calls[i].After(calls[i+ 1])") {
        t.Fatalf("mutated source contract is still present")
    }
}
