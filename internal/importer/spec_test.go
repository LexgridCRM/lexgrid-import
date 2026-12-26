package importer

import (
	"strings"
	"testing"
)

func TestColumnsMarkdown(t *testing.T) {
	all := ColumnsMarkdown(Entities, true)
	if !strings.HasPrefix(all, "Each file's first row is the header.") {
		t.Fatalf("guide missing:\n%.200s", all)
	}
	for _, e := range Entities {
		if !strings.Contains(all, "\n## "+e.File+"\n") {
			t.Errorf("no table for %s", e.File)
		}
	}
	if !strings.Contains(all, "| `matter_ref` | text | yes | `max=255` | matters.csv ref |") {
		t.Errorf("matter_staff matter_ref row missing")
	}

	one := ColumnsMarkdown([]Entity{Entities[1]}, false)
	if strings.Contains(one, "**Types**") || !strings.HasPrefix(one, "\n## contacts.csv\n") {
		t.Errorf("single file without guide:\n%.200s", one)
	}
}
