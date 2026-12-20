package importer

import (
	"reflect"
	"strings"
	"time"

	"github.com/LexgridCRM/lexgrid-import/internal/models"
)

type ColumnSpec struct {
	Column   string `json:"column"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Rules    string `json:"rules,omitempty"`
	PointsTo string `json:"pointsTo,omitempty"`
}

var metadataKeys = map[string]string{"referralSources": "referenceSources"}

func (e Entity) Spec() []ColumnSpec {
	cols, custom := columns(e.row)
	out := make([]ColumnSpec, 0, len(cols)+1)
	for _, c := range cols {
		sf := e.row.FieldByIndex(c.index)
		spec := ColumnSpec{Column: c.name}

		t := sf.Type
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		list := t.Kind() == reflect.Slice
		if list {
			t = t.Elem()
		}
		switch {
		case t == reflect.TypeFor[models.Date]():
			spec.Type = "date"
		case t == reflect.TypeFor[time.Time]():
			spec.Type = "timestamp"
		case t.Kind() == reflect.Int64:
			spec.Type = "integer"
		case t.Kind() == reflect.Float64:
			spec.Type = "number"
		case t.Kind() == reflect.Bool:
			spec.Type = "bool"
		default:
			spec.Type = "text"
		}
		if list {
			spec.Type = "list of " + spec.Type
		}

		var rules []string
		each := ""
		for _, r := range strings.Split(sf.Tag.Get("validate"), ",") {
			switch r {
			case "", "omitempty":
			case "required":
				spec.Required = true
			case "dive":
				each = "each "
			default:
				name, param, ok := strings.Cut(r, "=")
				if ok {
					words := strings.Fields(param)
					if f, found := e.row.FieldByName(words[0]); found && f.Tag.Get("csv") != "" {
						words[0] = f.Tag.Get("csv")
					}
					r = name + "=" + strings.Join(words, " ")
				}
				rules = append(rules, each+r)
			}
		}
		spec.Rules = strings.Join(rules, ", ")

		switch {
		case sf.Tag.Get("ref") != "":
			spec.PointsTo = sf.Tag.Get("ref") + ".csv ref"
		case sf.Tag.Get("lookup") != "":
			key := sf.Tag.Get("lookup")
			if k, ok := metadataKeys[key]; ok {
				key = k
			}
			spec.PointsTo = "metadata.json " + key + " id"
		case sf.Tag.Get("member") != "":
			spec.PointsTo = "member email"
		}
		out = append(out, spec)
	}
	if custom != nil {
		out = append(out, ColumnSpec{Column: customPrefix + "<key>", Type: "custom", PointsTo: "metadata.json customFields with entity " + e.Custom})
	}
	return out
}
