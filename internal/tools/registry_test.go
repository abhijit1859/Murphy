package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRegistryReadFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "project"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "outside.txt"), []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "project"))
	if err := os.WriteFile("example.txt", []byte("hello Murphy"), 0600); err != nil {
		t.Fatal(err)
	}

	r := NewRegistry()
	tool, ok := r.Get("read_file")
	if !ok || tool.Execute == nil || tool.Parameters == nil {
		t.Fatal("read_file is not fully registered")
	}

	got, err := r.Execute("read_file", map[string]any{"path": "example.txt"})
	if err != nil || got != "hello Murphy" {
		t.Fatalf("got %q, %v; want hello Murphy", got, err)
	}

	for _, args := range []map[string]any{
		nil,
		{"path": 123},
		{"path": ""},
		{"path": "../outside.txt"},
	} {
		if _, err := r.Execute("read_file", args); err == nil {
			t.Fatalf("expected an error for arguments %v", args)
		}
	}

	if _, err := r.Execute("unknown", nil); err == nil {
		t.Fatal("expected unknown tool error")
	}

	if err := r.Register(tool); err == nil {
		t.Fatal("expected duplicate registration error")
	}

	if err := r.Register(Tool{Name: "missing_handler"}); err == nil {
		t.Fatal("expected missing handler error")
	}

	if err := r.Register(Tool{
		Name: "echo",
		Execute: func(args map[string]any) (string, error) {
			return "echo", nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	list := r.List()
	if len(list) != 2 || list[0].Name != "echo" || list[1].Name != "read_file" {
		t.Fatal("expected both registered tools in name order")
	}

	raw, err := json.Marshal(tool)
	if err != nil {
		t.Fatal(err)
	}

	var declaration map[string]any
	if err := json.Unmarshal(raw, &declaration); err != nil {
		t.Fatal(err)
	}
	if declaration["name"] != "read_file" || declaration["parameters"] == nil {
		t.Fatal("missing declaration fields")
	}
	if _, exists := declaration["Execute"]; exists {
		t.Fatal("execution function must not be serialized")
	}
}
