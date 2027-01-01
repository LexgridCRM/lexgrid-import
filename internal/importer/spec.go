package importer

import (
	"fmt"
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
					for i, w := range words {
						if f, found := e.row.FieldByName(w); found && f.Tag.Get("csv") != "" {
							words[i] = f.Tag.Get("csv")
						}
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

const columnsGuide = `Each file's first row is the header. Column order doesn't matter, and optional columns can be left out. Leave a cell blank when there is no value.

**Types**

- ` + "`text`" + `: any text.
- ` + "`integer`" + `, ` + "`number`" + `: ` + "`42`" + `, ` + "`12.5`" + `.
- ` + "`bool`" + `: ` + "`true`" + ` or ` + "`false`" + `.
- ` + "`date`" + `: ` + "`2024-03-01`" + `. An RFC 3339 timestamp is also accepted and only its date is kept.
- ` + "`timestamp`" + `: RFC 3339 with an offset, ` + "`2024-03-01T09:00:00-05:00`" + `.
- ` + "`list of …`" + `: values separated by ` + "`|`" + `, ` + "`pi|auto`" + `.
- ` + "`custom`" + `: a custom field, named ` + "`cf.<key>`" + `. Its key and type come from ` + "`metadata.json`" + ` ` + "`customFields`" + `.

**Rules** (validation issues use the same words)

- ` + "`max=N`" + `: at most N characters. On a list, before ` + "`each`" + `, at most N items.
- ` + "`e164`" + `: phone in E.164, ` + "`+12025550123`" + `.
- ` + "`phone_label`" + `: a phone in E.164, then optionally a space and a label of at most 50 characters, ` + "`+17185550100 Mother`" + `.
- ` + "`subtask`" + `: the subtask's text, at most 300 characters. Start it with ` + "`[x]`" + ` when it's done, ` + "`[x] Call the client`" + `.
- ` + "`reminder`" + `: ` + "`email`" + ` or ` + "`popup`" + `, a space, then an RFC 3339 timestamp, ` + "`email 2024-03-01T09:00:00-05:00`" + `.
- ` + "`email`" + `, ` + "`url`" + `: a valid email address or URL.
- ` + "`oneof=a b c`" + `: exactly one of the listed values.
- ` + "`gt=0`" + `, ` + "`gte=0`" + `, ` + "`lte=99.99`" + `: number bounds.
- ` + "`iso3166_1_alpha2`" + `: two-letter country code, ` + "`US`" + `.
- ` + "`alphanum`" + `: letters and digits only.
- ` + "`ssn`" + `: US social security number, ` + "`123-45-6789`" + `.
- ` + "`ein`" + `: US employer identification number, ` + "`12-3456789`" + `.
- ` + "`a|b`" + `: either rule, so ` + "`ssn|ein`" + ` takes ` + "`123-45-6789`" + ` or ` + "`12-3456789`" + `.
- ` + "`required_if=col value`" + `: required when ` + "`col`" + ` has that value.
- ` + "`required_without=col`" + `: required when ` + "`col`" + ` is blank.
- ` + "`required_with=a b`" + `: required when any of those columns is set (a bool counts when it's ` + "`true`" + `).
- ` + "`excluded_unless=col value`" + `: must be blank unless ` + "`col`" + ` has that value.
- ` + "`excluded_if=col value`" + `: must be blank when ` + "`col`" + ` has that value.
- ` + "`excluded_with=col`" + `: must be blank when ` + "`col`" + ` is set.
- ` + "`gtefield=col`" + `: must not be before ` + "`col`" + `.
- ` + "`each …`" + `: the rule applies to every item of the list.

**Points to**

- ` + "`<file>.csv ref`" + `: the ` + "`ref`" + ` of a row in that file.
- ` + "`metadata.json <key> id`" + `: an ` + "`id`" + ` from that list in ` + "`metadata.json`" + `.
- ` + "`member email`" + `: the email of a member listed in ` + "`metadata.json`" + ` ` + "`members`" + `.
`

func ColumnsMarkdown(entities []Entity, guide bool) string {
	var b strings.Builder
	if guide {
		b.WriteString(columnsGuide)
	}
	for _, e := range entities {
		fmt.Fprintf(&b, "\n## %s\n\n| column | type | required | rules | points to |\n|---|---|---|---|---|\n", e.File)
		for _, c := range e.Spec() {
			req, rules := "", ""
			if c.Required {
				req = "yes"
			}
			if c.Rules != "" {
				rules = "`" + strings.ReplaceAll(c.Rules, "|", "\\|") + "`"
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s |\n", c.Column, c.Type, req, rules, c.PointsTo)
		}
	}
	return b.String()
}
