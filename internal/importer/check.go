package importer

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/LexgridCRM/lexgrid-import/internal/models"
)

type Dataset map[string][]Record

func Load(dir string) (Dataset, []Issue) {
	ds := make(Dataset, len(Entities))
	var issues []Issue
	for _, e := range Entities {
		recs, is := ReadFile(dir, e)
		ds[e.Name] = recs
		issues = append(issues, is...)
	}
	return ds, issues
}

func Parse(files map[string][]byte) (Dataset, []Issue) {
	ds := make(Dataset, len(Entities))
	var issues []Issue
	for _, e := range Entities {
		body, ok := files[e.File]
		if !ok {
			continue
		}
		recs, is := e.Read(bytes.NewReader(body))
		ds[e.Name] = recs
		issues = append(issues, is...)
	}
	return ds, issues
}

func Check(ds Dataset, md *Metadata) []Issue {
	ix := md.index()
	refs := make(map[string]map[string]bool, len(Entities))
	valid := make(map[string]map[string]bool, len(Entities))
	var issues []Issue

	for _, e := range Entities {
		seen := make(map[string]int, len(ds[e.Name]))
		valid[e.Name] = map[string]bool{}
		for _, rec := range ds[e.Name] {
			ref := reflect.ValueOf(rec.Row).Elem().FieldByName("Ref").String()
			if ref == "" {
				continue
			}
			if rec.Valid {
				valid[e.Name][ref] = true
			}
			if first, ok := seen[ref]; ok {
				issues = append(issues, Issue{e.File, rec.Line, "ref", fmt.Sprintf("duplicate ref, first used on row %d", first)})
				continue
			}
			seen[ref] = rec.Line
		}
		set := make(map[string]bool, len(seen))
		for r := range seen {
			set[r] = true
		}
		refs[e.Name] = set
	}

	for _, e := range Entities {
		cols, _ := columns(e.row)
		for _, rec := range ds[e.Name] {
			if !rec.Valid {
				continue
			}
			v := reflect.ValueOf(rec.Row).Elem()
			add := func(col, reason string) {
				issues = append(issues, Issue{e.File, rec.Line, col, reason})
			}
			for _, c := range cols {
				sf := e.row.FieldByIndex(c.index)
				f := v.FieldByIndex(c.index)
				if target := sf.Tag.Get("ref"); target != "" {
					for _, r := range strs(f) {
						switch {
						case !refs[target][r]:
							add(c.name, fmt.Sprintf("no %s row with ref %q", target, r))
						case !valid[target][r]:
							add(c.name, fmt.Sprintf("%s row %q has errors and will not be imported", target, r))
						}
					}
				}
				if sf.Tag.Get("member") != "" {
					for _, m := range strs(f) {
						if _, ok := ix.members[strings.ToLower(m)]; !ok {
							add(c.name, fmt.Sprintf("%q is not a team member", m))
						}
					}
				}
				if name := sf.Tag.Get("lookup"); name != "" {
					for _, id := range ints(f) {
						if !ix.lookups[name][id] {
							add(c.name, fmt.Sprintf("%d is not a known %s id", id, name))
						}
					}
				}
			}
			if e.Custom != "" {
				for key, raw := range v.FieldByName("Custom").Interface().(map[string]string) {
					cf, ok := ix.custom[e.Custom][key]
					if !ok {
						add(customPrefix+key, "unknown custom field for "+e.Custom)
						continue
					}
					if reason := checkCustom(cf, raw); reason != "" {
						add(customPrefix+key, reason)
					}
				}
			}
			if sub := v.FieldByName("SubPracticeID"); sub.IsValid() && !sub.IsNil() {
				area, known := ix.subAreas[sub.Elem().Int()]
				if pa := v.FieldByName("PracticeAreaID"); known && !pa.IsNil() && pa.Elem().Int() != area {
					add("sub_practice_area_id", fmt.Sprintf("belongs to practice area %d, not %d", area, pa.Elem().Int()))
				}
			}
			if col, reason := rowRule(v); reason != "" {
				add(col, reason)
			}
		}
	}

	primary := map[string]int{}
	for _, rec := range ds["matter_staff"] {
		r, ok := rec.Row.(*MatterStaffRow)
		if !ok || !rec.Valid || !r.IsPrimary {
			continue
		}
		if first, ok := primary[r.MatterRef]; ok {
			issues = append(issues, Issue{"matter_staff.csv", rec.Line, "is_primary",
				fmt.Sprintf("matter %q already has a primary staff member on row %d", r.MatterRef, first)})
			continue
		}
		primary[r.MatterRef] = rec.Line
	}
	return issues
}

func rowRule(v reflect.Value) (string, string) {
	switch r := v.Addr().Interface().(type) {
	case *CompanyRow:
		if r.ParentCompanyRef != nil && *r.ParentCompanyRef == r.Ref {
			return "parent_company_ref", "company cannot be its own parent"
		}
	case *MatterRow:
		if r.DateOpened != nil && r.DateClosed != nil && r.DateClosed.Before(r.DateOpened.Time) {
			return "date_closed", "before date_opened"
		}
	case *TaskRow:
		if r.Status == "completed" && r.CompletedAt == nil {
			return "completed_at", "required when status is completed"
		}
	case *NoteRow:
		parents := 0
		for _, ref := range []*string{r.MatterRef, r.ContactRef, r.CompanyRef, r.LeadRef, r.TaskRef} {
			if ref != nil {
				parents++
			}
		}
		if parents == 0 {
			return "matter_ref", "note must point at a matter, contact, company, lead or task"
		}
		if parents > 1 {
			return "matter_ref", "note can point at only one of matter, contact, company, lead or task"
		}
	}
	return "", ""
}

func checkCustom(cf CustomField, raw string) string {
	switch cf.Type {
	case "text":
		if len(raw) > 2000 {
			return "longer than 2000 characters"
		}
	case "integer":
		if _, err := strconv.ParseInt(raw, 10, 64); err != nil {
			return "not an integer"
		}
	case "float":
		if _, err := strconv.ParseFloat(raw, 64); err != nil {
			return "not a number"
		}
	case "bool":
		if _, err := strconv.ParseBool(raw); err != nil {
			return "not true or false"
		}
	case "date":
		if _, err := models.ParseDate(raw); err != nil {
			return "not a date (YYYY-MM-DD) or an RFC3339 timestamp with offset"
		}
	case "dropdown":
		if !slices.Contains(cf.Options, raw) {
			return fmt.Sprintf("%q is not one of the options", raw)
		}
	case "checkbox":
		for _, p := range strings.Split(raw, listSep) {
			if p = strings.TrimSpace(p); p != "" && !slices.Contains(cf.Options, p) {
				return fmt.Sprintf("%q is not one of the options", p)
			}
		}
	}
	return ""
}

func strs(f reflect.Value) []string {
	switch f.Kind() {
	case reflect.Pointer:
		if f.IsNil() {
			return nil
		}
		return strs(f.Elem())
	case reflect.String:
		if f.String() == "" {
			return nil
		}
		return []string{f.String()}
	case reflect.Slice:
		out := make([]string, 0, f.Len())
		for i := range f.Len() {
			out = append(out, strs(f.Index(i))...)
		}
		return out
	}
	return nil
}

func ints(f reflect.Value) []int64 {
	switch f.Kind() {
	case reflect.Pointer:
		if f.IsNil() {
			return nil
		}
		return ints(f.Elem())
	case reflect.Int64:
		if f.Int() == 0 {
			return nil
		}
		return []int64{f.Int()}
	case reflect.Slice:
		out := make([]int64, 0, f.Len())
		for i := range f.Len() {
			out = append(out, ints(f.Index(i))...)
		}
		return out
	}
	return nil
}
