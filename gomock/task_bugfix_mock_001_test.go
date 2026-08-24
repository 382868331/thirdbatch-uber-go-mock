package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock001SourceContract(t *testing.T) {
    source, err := os.ReadFile("call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "vArgsType := c.methodType.In(c.methodType.NumIn() - 1)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "vArgsType := c.methodType.In(c.methodType.NumIn() + 1)") {
        t.Fatalf("mutated source contract is still present")
    }
}
