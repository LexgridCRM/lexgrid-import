package models

import (
	"fmt"
	"strings"
	"time"
)

const DateLayout = "2006-01-02"

type Date struct {
	time.Time
}

func NewDate(t time.Time) Date {
	y, m, d := t.Date()
	return Date{time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

func ParseDate(s string) (Date, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(DateLayout, s); err == nil {
		return Date{t}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return Date{}, fmt.Errorf("date %q: want %s or RFC 3339", s, DateLayout)
	}
	return NewDate(t), nil
}

func (d Date) String() string {
	return d.Format(DateLayout)
}

type Lookup struct {
	ID int64 `json:"id"`
}

type SubPracticeArea struct {
	ID             int64 `json:"id"`
	PracticeAreaID int64 `json:"practiceAreaID"`
}

type MetaStruct struct {
	Offices          []Lookup          `json:"offices"`
	PracticeAreas    []Lookup          `json:"practiceAreas"`
	SubPracticeAreas []SubPracticeArea `json:"subPracticeAreas"`
	MatterStages     []Lookup          `json:"matterStages"`
	ReferenceSources []Lookup          `json:"referenceSources"`
	Industries       []Lookup          `json:"industries"`
	EventTypes       []Lookup          `json:"eventTypes"`
	ContactGroups    []Lookup          `json:"contactGroups"`
}
