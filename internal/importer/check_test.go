package importer

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheck(t *testing.T) {
	data := writeFiles(t, map[string]string{
		"contacts.csv": "ref,first_name,last_name,source_id,cf.dob_place\n" +
			"c1,Jo,Li,7,Queens\n" +
			"c1,Al,Bo,99,\n",
		"matters.csv": "ref,title,billing_method,matter_stage_id,cf.court\n" +
			"m1,Li v Bo,contingency,3,Kings\n" +
			"m2,X v Y,flat,,Bronx\n" +
			"m3,No Fee v Doe,unknown,,\n",
		"matter_staff.csv": "ref,matter_ref,member,fee,is_primary\n" +
			"s1,m1,ANN@firm.com,40,true\n" +
			"s2,m2,gone@firm.com,,true\n" +
			"s3,m1,bo@firm.com,,true\n" +
			"s4,m1,ann@firm.com,,false\n",
		"matter_parties.csv": "ref,matter_ref,contact_ref,role\n" +
			"p1,m1,c1,client\n" +
			"p2,m9,c1,client\n",
		"notes.csv": "ref,name,note,matter_ref,contact_ref\n" +
			"n1,Call,hello,,\n" +
			"n2,Call,hi,m1,c1\n",
	})
	meta := writeFiles(t, map[string]string{
		MetadataFile: `{"templateVersion":"1","teamID":5,
			"members":[{"email":"ann@firm.com","userID":"u1"},{"email":"bo@firm.com","userID":"u2"}],
			"matterStages":[{"id":3}],"referenceSources":[{"id":7}],
			"customFields":[{"entity":"matter","key":"court","type":"dropdown","options":["Kings","Queens"]}]}`,
	})

	md, err := ReadMetadata(meta)
	if err != nil {
		t.Fatal(err)
	}
	ds, issues := Load(data)
	if len(issues) != 0 {
		t.Fatalf("parse issues: %+v", issues)
	}
	issues = Check(ds, md)

	want := map[[3]any]bool{
		{"contacts.csv", 3, "ref"}:              true,
		{"contacts.csv", 3, "source_id"}:        true,
		{"contacts.csv", 2, "cf.dob_place"}:     true,
		{"matter_staff.csv", 3, "member"}:       true,
		{"matter_staff.csv", 4, "is_primary"}:   true,
		{"matters.csv", 3, "cf.court"}:          true,
		{"matter_parties.csv", 3, "matter_ref"}: true,
		{"notes.csv", 2, "matter_ref"}:          true,
		{"notes.csv", 3, "matter_ref"}:          true,
	}
	for _, is := range issues {
		k := [3]any{is.File, is.Row, is.Column}
		if !want[k] {
			t.Errorf("unexpected issue %+v", is)
		}
		delete(want, k)
	}
	for k := range want {
		t.Errorf("missing issue %v", k)
	}
}

func TestReadMetadataVersion(t *testing.T) {
	meta := writeFiles(t, map[string]string{MetadataFile: `{"templateVersion":"0","teamID":5}`})
	if _, err := ReadMetadata(meta); err == nil {
		t.Fatal("want version error")
	}
}

func TestCustomDateTakesPlainDate(t *testing.T) {
	data := writeFiles(t, map[string]string{
		"matters.csv": "ref,title,billing_method,cf.accident\n" +
			"m1,A v B,unknown,2024-03-01\n" +
			"m2,C v D,unknown,2024-03-01T09:00:00-05:00\n" +
			"m3,E v F,unknown,03/01/2024\n",
	})
	meta := writeFiles(t, map[string]string{
		MetadataFile: `{"templateVersion":"1","teamID":5,"customFields":[{"entity":"matter","key":"accident","type":"date"}]}`,
	})
	md, err := ReadMetadata(meta)
	if err != nil {
		t.Fatal(err)
	}
	ds, issues := Load(data)
	if len(issues) != 0 {
		t.Fatalf("parse issues: %+v", issues)
	}
	issues = Check(ds, md)
	if len(issues) != 1 || issues[0].Row != 4 || issues[0].Column != "cf.accident" {
		t.Fatalf("want only m3 flagged, got %+v", issues)
	}
}

func TestSubPracticeAreaMustMatch(t *testing.T) {
	data := writeFiles(t, map[string]string{
		"matters.csv": "ref,title,billing_method,practice_area_id,sub_practice_area_id\n" +
			"m1,A v B,unknown,1,12\n" +
			"m2,C v D,unknown,,12\n" +
			"m3,E v F,unknown,2,12\n" +
			"m4,G v H,unknown,1,99\n",
	})
	meta := writeFiles(t, map[string]string{
		MetadataFile: `{"templateVersion":"1","teamID":5,"practiceAreas":[{"id":1},{"id":2}],
			"subPracticeAreas":[{"id":12,"practiceAreaID":1}]}`,
	})
	md, err := ReadMetadata(meta)
	if err != nil {
		t.Fatal(err)
	}
	ds, issues := Load(data)
	if len(issues) != 0 {
		t.Fatalf("parse issues: %+v", issues)
	}
	want := map[int]bool{4: true, 5: true}
	for _, is := range Check(ds, md) {
		if !want[is.Row] || is.Column != "sub_practice_area_id" {
			t.Fatalf("unexpected issue %+v", is)
		}
		delete(want, is.Row)
	}
	if len(want) > 0 {
		t.Fatalf("missing issues for rows %v", want)
	}
}
