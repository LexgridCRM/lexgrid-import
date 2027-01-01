package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/LexgridCRM/lexgrid-import/internal/models"

	"github.com/go-playground/validator/v10"
)

const (
	listSep      = "|"
	customPrefix = "cf."
	customTag    = "cf.*"
)

type Issue struct {
	File   string `json:"file" example:"contacts.csv"`
	Row    int    `json:"row" example:"14"`
	Column string `json:"column" example:"email"`
	Reason string `json:"reason" example:"email"`
}

type Record struct {
	Line  int
	Row   any
	Valid bool
}

type column struct {
	name  string
	label string
	index []int
}

var validate = func() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return f.Tag.Get("csv")
	})
	if err := v.RegisterValidation("phone_label", func(fl validator.FieldLevel) bool {
		number, label, _ := strings.Cut(strings.TrimSpace(fl.Field().String()), " ")
		return v.Var(number, "e164") == nil && utf8.RuneCountInString(strings.TrimSpace(label)) <= 50
	}); err != nil {
		panic(err)
	}
	v.RegisterStructValidation(func(sl validator.StructLevel) {
		row := sl.Current().Interface().(LeadRow)
		if row.LeadType != "company" {
			return
		}
		p := reflect.ValueOf(row.PersonCols)
		for i := range p.NumField() {
			if !p.Field(i).IsZero() {
				f := p.Type().Field(i)
				sl.ReportError(p.Field(i).Interface(), f.Tag.Get("csv"), f.Name, "excluded_if", "LeadType company")
			}
		}
		if row.PrivateNotes != nil && utf8.RuneCountInString(*row.PrivateNotes) > 2000 {
			sl.ReportError(*row.PrivateNotes, "private_notes", "PrivateNotes", "max", "2000")
		}
	}, LeadRow{})
	if err := v.RegisterValidation("subtask", func(fl validator.FieldLevel) bool {
		text, _ := splitSubtask(fl.Field().String())
		return text != "" && utf8.RuneCountInString(text) <= 300
	}); err != nil {
		panic(err)
	}
	if err := v.RegisterValidation("reminder", func(fl validator.FieldLevel) bool {
		_, _, ok := splitReminder(fl.Field().String())
		return ok
	}); err != nil {
		panic(err)
	}
	return v
}()

func columns(t reflect.Type) (cols []column, custom []int) {
	var walk func(t reflect.Type, prefix []int)
	walk = func(t reflect.Type, prefix []int) {
		for i := range t.NumField() {
			f := t.Field(i)
			idx := append(append([]int{}, prefix...), i)
			if f.Anonymous && f.Type.Kind() == reflect.Struct {
				walk(f.Type, idx)
				continue
			}
			tag := f.Tag.Get("csv")
			switch tag {
			case "":
			case customTag:
				custom = idx
			default:
				cols = append(cols, column{tag, f.Tag.Get("name"), idx})
			}
		}
	}
	walk(t, nil)
	return cols, custom
}

func (e Entity) Header() []string {
	cols, _ := columns(e.row)
	h := make([]string, len(cols))
	for i, c := range cols {
		h[i] = c.name
	}
	return h
}

func WriteTemplates(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, e := range Entities {
		f, err := os.Create(filepath.Join(dir, e.File))
		if err != nil {
			return err
		}
		if err := errors.Join(csv.NewWriter(f).WriteAll([][]string{e.Header()}), f.Close()); err != nil {
			return err
		}
	}
	return nil
}

func (e Entity) Read(r io.Reader) ([]Record, []Issue) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err == io.EOF {
		return nil, nil
	}
	if err != nil {
		return nil, []Issue{{File: e.File, Row: 1, Reason: err.Error()}}
	}

	cols, customIdx := columns(e.row)
	byName := make(map[string]column, len(cols))
	labels := make(map[string]bool)
	for _, c := range cols {
		byName[c.name] = c
		if c.label != "" {
			labels[c.label] = true
		}
	}

	var issues []Issue
	plan := make([]*column, len(header))
	skip := make([]bool, len(header))
	seen := make(map[string]bool, len(header))
	for i, h := range header {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))
		header[i] = h
		if seen[h] {
			issues = append(issues, Issue{e.File, 1, h, "duplicate column"})
			continue
		}
		seen[h] = true
		if c, ok := byName[h]; ok {
			plan[i] = &c
			continue
		}
		if labels[h] {
			skip[i] = true
			continue
		}
		if customIdx != nil && strings.HasPrefix(h, customPrefix) && len(h) > len(customPrefix) {
			continue
		}
		issues = append(issues, Issue{e.File, 1, h, "unknown column"})
	}
	for _, c := range cols {
		if !seen[c.name] && isRequired(e.row, c) {
			issues = append(issues, Issue{e.File, 1, c.name, "missing required column"})
		}
	}
	if len(issues) > 0 {
		return nil, issues
	}

	var rows []Record
	line := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			issues = append(issues, Issue{e.File, line, "", err.Error()})
			continue
		}
		if len(rec) != len(header) {
			issues = append(issues, Issue{e.File, line, "", fmt.Sprintf("expected %d fields, got %d", len(header), len(rec))})
			continue
		}

		ptr := reflect.New(e.row)
		v := ptr.Elem()
		bad := false
		for i, raw := range rec {
			raw = strings.TrimSpace(raw)
			if raw == "" || skip[i] {
				continue
			}
			if plan[i] == nil {
				m := v.FieldByIndex(customIdx)
				if m.IsNil() {
					m.Set(reflect.MakeMap(m.Type()))
				}
				m.SetMapIndex(reflect.ValueOf(strings.TrimPrefix(header[i], customPrefix)), reflect.ValueOf(raw))
				continue
			}
			if err := setField(v.FieldByIndex(plan[i].index), raw); err != nil {
				issues = append(issues, Issue{e.File, line, plan[i].name, err.Error()})
				bad = true
			}
		}
		if !bad {
			if err := validate.Struct(ptr.Interface()); err != nil {
				bad = true
				var verrs validator.ValidationErrors
				if !errors.As(err, &verrs) {
					issues = append(issues, Issue{e.File, line, "", err.Error()})
				}
				for _, fe := range verrs {
					issues = append(issues, Issue{e.File, line, fe.Field(), reason(e.row, fe)})
				}
			}
		}
		rows = append(rows, Record{line, ptr.Interface(), !bad})
	}
	return rows, issues
}

func isRequired(t reflect.Type, c column) bool {
	tag := t.FieldByIndex(c.index).Tag.Get("validate")
	return strings.HasPrefix(tag, "required,") || tag == "required"
}

func reason(row reflect.Type, fe validator.FieldError) string {
	if fe.Param() == "" {
		return fe.Tag()
	}
	words := strings.Fields(fe.Param())
	for i, w := range words {
		if f, ok := row.FieldByName(w); ok && f.Tag.Get("csv") != "" {
			words[i] = f.Tag.Get("csv")
		}
	}
	return fe.Tag() + "=" + strings.Join(words, " ")
}

func setField(f reflect.Value, raw string) error {
	if f.Kind() == reflect.Pointer {
		p := reflect.New(f.Type().Elem())
		if err := setField(p.Elem(), raw); err != nil {
			return err
		}
		f.Set(p)
		return nil
	}

	if f.Type() == reflect.TypeFor[models.Date]() {
		d, err := models.ParseDate(raw)
		if err != nil {
			return errors.New("not a date (YYYY-MM-DD)")
		}
		f.Set(reflect.ValueOf(d))
		return nil
	}

	if f.Type() == reflect.TypeFor[time.Time]() {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return errors.New("not an RFC3339 timestamp with offset")
		}
		f.Set(reflect.ValueOf(t))
		return nil
	}

	switch f.Kind() {
	case reflect.String:
		f.SetString(raw)
	case reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return errors.New("not an integer")
		}
		f.SetInt(n)
	case reflect.Float64:
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return errors.New("not a number")
		}
		f.SetFloat(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return errors.New("not true or false")
		}
		f.SetBool(b)
	case reflect.Slice:
		parts := strings.Split(raw, listSep)
		s := reflect.MakeSlice(f.Type(), 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			el := reflect.New(f.Type().Elem()).Elem()
			if err := setField(el, p); err != nil {
				return err
			}
			s = reflect.Append(s, el)
		}
		f.Set(s)
	default:
		return fmt.Errorf("unsupported type %s", f.Type())
	}
	return nil
}

func ReadFile(dir string, e Entity) ([]Record, []Issue) {
	f, err := os.Open(filepath.Join(dir, e.File))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []Issue{{File: e.File, Reason: err.Error()}}
	}
	defer f.Close() //nolint:errcheck
	return e.Read(f)
}
