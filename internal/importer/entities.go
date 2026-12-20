package importer

import "reflect"

const TemplateVersion = "1"

type Entity struct {
	Name   string
	File   string
	Custom string
	row    reflect.Type
}

var Entities = []Entity{
	{"companies", "companies.csv", "company", reflect.TypeFor[CompanyRow]()},
	{"contacts", "contacts.csv", "contact", reflect.TypeFor[ContactRow]()},
	{"leads", "leads.csv", "lead", reflect.TypeFor[LeadRow]()},
	{"matters", "matters.csv", "matter", reflect.TypeFor[MatterRow]()},
	{"matter_staff", "matter_staff.csv", "", reflect.TypeFor[MatterStaffRow]()},
	{"matter_parties", "matter_parties.csv", "", reflect.TypeFor[MatterPartyRow]()},
	{"stage_history", "stage_history.csv", "", reflect.TypeFor[StageHistoryRow]()},
	{"tasks", "tasks.csv", "", reflect.TypeFor[TaskRow]()},
	{"events", "events.csv", "", reflect.TypeFor[EventRow]()},
	{"notes", "notes.csv", "", reflect.TypeFor[NoteRow]()},
}

func EntityByName(name string) (Entity, bool) {
	for _, e := range Entities {
		if e.Name == name {
			return e, true
		}
	}
	return Entity{}, false
}
