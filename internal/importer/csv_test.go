package importer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadMatters(t *testing.T) {
	e, _ := EntityByName("matters")
	in := "ref,title,billing_method,tags,date_opened,cf.court\n" +
		"m1,Smith v Jones,contingency,pi|auto,2024-01-02T09:00:00-05:00,Kings\n" +
		"m2,,barter,,01/02/2024,\n" +
		"m3,Doe v Roe,hourly,,2024-01-02,\n"
	rows, issues := e.Read(strings.NewReader(in))

	if len(rows) != 3 || !rows[0].Valid || rows[1].Valid || !rows[2].Valid {
		t.Fatalf("want rows 1 and 3 valid and row 2 invalid, got %+v", rows)
	}
	m := rows[0].Row.(*MatterRow)
	if m.Ref != "m1" || len(m.Tags) != 2 || m.DateOpened == nil || m.Custom["court"] != "Kings" {
		t.Fatalf("bad row: %+v", m)
	}
	if got := m.DateOpened.String(); got != "2024-01-02" {
		t.Fatalf("RFC3339 date_opened: got %s want 2024-01-02", got)
	}
	if m3 := rows[2].Row.(*MatterRow); m3.DateOpened == nil || m3.DateOpened.String() != "2024-01-02" {
		t.Fatalf("plain date_opened: got %+v", m3.DateOpened)
	}

	want := map[string]bool{"date_opened": true}
	for _, is := range issues {
		if is.Row != 3 {
			t.Fatalf("unexpected issue: %+v", is)
		}
		delete(want, is.Column)
	}
	if len(want) > 0 {
		t.Fatalf("missing issues, got %+v", issues)
	}
}

func TestReadHeaderProblems(t *testing.T) {
	e, _ := EntityByName("matter_parties")
	_, issues := e.Read(strings.NewReader("ref,matter_ref,colour\n"))
	cols := map[string]bool{}
	for _, is := range issues {
		cols[is.Column] = true
	}
	if !cols["colour"] || !cols["role"] {
		t.Fatalf("got %+v", issues)
	}
}

func TestPartyNeedsOneSide(t *testing.T) {
	e, _ := EntityByName("matter_parties")
	in := "ref,matter_ref,contact_ref,company_ref,role\np1,m1,,,client\np2,m1,c1,co1,client\np3,m1,c1,,client\n"
	rows, issues := e.Read(strings.NewReader(in))
	if len(rows) != 3 || !rows[2].Valid || rows[0].Valid || rows[1].Valid || len(issues) == 0 {
		t.Fatalf("rows=%d issues=%+v", len(rows), issues)
	}
}

func TestWriteTemplates(t *testing.T) {
	dir := t.TempDir()
	if err := WriteTemplates(dir); err != nil {
		t.Fatal(err)
	}
	for _, e := range Entities {
		b, err := os.ReadFile(filepath.Join(dir, e.File))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(b), "ref,") {
			t.Fatalf("%s header: %q", e.File, b)
		}
		rows, issues := ReadFile(dir, e)
		if len(rows) != 0 || len(issues) != 0 {
			t.Fatalf("%s: %v %v", e.File, rows, issues)
		}
	}
}

func TestReadContactLanguages(t *testing.T) {
	e, _ := EntityByName("contacts")
	in := "ref,first_name,last_name,language\n" +
		"c1,Ana,Diaz,English|Spanish\n" +
		"c2,Bo,Li,\n" +
		"c3,Cy,Ng,English|" + strings.Repeat("x", 51) + "\n"
	rows, _ := e.Read(strings.NewReader(in))

	if len(rows) != 3 || !rows[0].Valid || !rows[1].Valid || rows[2].Valid {
		t.Fatalf("want rows 1 and 2 valid and row 3 invalid, got %+v", rows)
	}
	if got := rows[0].Row.(*ContactRow).Language; len(got) != 2 || got[0] != "English" || got[1] != "Spanish" {
		t.Fatalf("language: got %q", got)
	}
	if got := rows[1].Row.(*ContactRow).Language; len(got) != 0 {
		t.Fatalf("empty language: got %q", got)
	}
}

func TestOptionalBlanksStayBlank(t *testing.T) {
	leads, _ := EntityByName("leads")
	rows, issues := leads.Read(strings.NewReader("ref,lead_type,first_name,last_name,status,lead_details\n" +
		"l1,contact,Jo,Li,new,\n" +
		"l2,contact,,Li,new,\n"))
	if len(rows) != 2 || !rows[0].Valid || rows[1].Valid {
		t.Fatalf("want l1 valid without lead_details and l2 invalid, got %+v", rows)
	}
	if len(issues) != 1 || issues[0].Column != "first_name" || issues[0].Reason != "required_if=lead_type contact" {
		t.Fatalf("want first_name required_if=lead_type contact, got %+v", issues)
	}

	tasks, _ := EntityByName("tasks")
	rows, issues = tasks.Read(strings.NewReader("ref,title,priority,status,due_date\nt1,Call client,low,incompleted,\n"))
	if len(issues) != 0 || !rows[0].Valid || rows[0].Row.(*TaskRow).DueDate != nil {
		t.Fatalf("want a task without due_date to stay valid and blank, got %+v %+v", rows, issues)
	}
}

func TestContactReachColumns(t *testing.T) {
	contacts, _ := EntityByName("contacts")
	rows, issues := contacts.Read(strings.NewReader("ref,first_name,last_name,fax,other_phones,website,linkedin_url\n" +
		"c1,Jo,Li,+12025551299,+17185550100 Mother | +17185550101,https://jo.example.com,https://www.linkedin.com/in/jo\n" +
		"c2,Jo,Li,,(718) 555-0100 mother,,\n" +
		"c3,Jo,Li,,,jo dot com,linkedin.com/in/jo\n"))
	if len(rows) != 3 || !rows[0].Valid || rows[1].Valid || rows[2].Valid {
		t.Fatalf("want c1 valid and c2, c3 invalid, got %+v %+v", rows, issues)
	}
	want := map[string]string{"other_phones[0]": "phone_label", "website": "url", "linkedin_url": "url"}
	for _, is := range issues {
		if want[is.Column] != is.Reason {
			t.Fatalf("unexpected issue: %+v", is)
		}
		delete(want, is.Column)
	}
	if len(want) > 0 {
		t.Fatalf("missing issues %v, got %+v", want, issues)
	}
	c := rows[0].Row.(*ContactRow)
	if strings.Join(c.OtherPhones, "|") != "+17185550100 Mother|+17185550101" || *c.LinkedInURL != "https://www.linkedin.com/in/jo" {
		t.Fatalf("bad row: %+v %+v", c.OtherPhones, c.SocialCols)
	}
}
