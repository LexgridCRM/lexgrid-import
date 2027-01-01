package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LexgridCRM/lexgrid-import/internal/models"
)

const MetadataFile = "metadata.json"

type Member struct {
	Email  string `json:"email" example:"jordan.harper@ashgrovelaw.example"`
	UserID string `json:"userID" example:"user_2qN8vX4kT7mR1pL9sB3wZ6yH5dC"`
	Name   string `json:"name" example:"Jordan Harper"`
}

type CustomField struct {
	Entity  string   `json:"entity" example:"matter"`
	Key     string   `json:"key" example:"collision_type"`
	Label   string   `json:"label" example:"Collision type"`
	Type    string   `json:"type" example:"dropdown"`
	Options []string `json:"options,omitempty" example:"Rear-end,T-bone,Sideswipe,Head-on"`
}

type Metadata struct {
	TemplateVersion string        `json:"templateVersion" example:"1"`
	TeamID          int64         `json:"teamID" example:"7"`
	ExportedAt      time.Time     `json:"exportedAt" format:"date-time" example:"2026-04-02T09:15:44Z"`
	Members         []Member      `json:"members"`
	CustomFields    []CustomField `json:"customFields"`
	models.MetaStruct
}

func (md *Metadata) lookupIDs() map[string][]int64 {
	out := map[string][]int64{}
	for _, x := range md.Offices {
		out["offices"] = append(out["offices"], x.ID)
	}
	for _, x := range md.PracticeAreas {
		out["practiceAreas"] = append(out["practiceAreas"], x.ID)
	}
	for _, x := range md.SubPracticeAreas {
		out["subPracticeAreas"] = append(out["subPracticeAreas"], x.ID)
	}
	for _, x := range md.MatterStages {
		out["matterStages"] = append(out["matterStages"], x.ID)
	}
	for _, x := range md.ReferenceSources {
		out["referralSources"] = append(out["referralSources"], x.ID)
	}
	for _, x := range md.Industries {
		out["industries"] = append(out["industries"], x.ID)
	}
	for _, x := range md.EventTypes {
		out["eventTypes"] = append(out["eventTypes"], x.ID)
	}
	for _, x := range md.ContactGroups {
		out["contactGroups"] = append(out["contactGroups"], x.ID)
	}
	return out
}

func ReadMetadata(dir string) (*Metadata, error) {
	b, err := os.ReadFile(filepath.Join(dir, MetadataFile))
	if err != nil {
		return nil, err
	}
	var md Metadata
	if err := json.Unmarshal(b, &md); err != nil {
		return nil, fmt.Errorf("%s: %w", MetadataFile, err)
	}
	if md.TemplateVersion != TemplateVersion {
		return nil, fmt.Errorf("%s: template version %q, this tool expects %q; download fresh metadata", MetadataFile, md.TemplateVersion, TemplateVersion)
	}
	if md.TeamID <= 0 {
		return nil, errors.New(MetadataFile + ": missing teamID")
	}
	return &md, nil
}

type index struct {
	members  map[string]string
	lookups  map[string]map[int64]bool
	custom   map[string]map[string]CustomField
	subAreas map[int64]int64
}

func (md *Metadata) index() index {
	ix := index{
		members:  make(map[string]string, len(md.Members)),
		lookups:  make(map[string]map[int64]bool),
		custom:   make(map[string]map[string]CustomField),
		subAreas: make(map[int64]int64, len(md.SubPracticeAreas)),
	}
	for _, x := range md.SubPracticeAreas {
		ix.subAreas[x.ID] = x.PracticeAreaID
	}
	for _, m := range md.Members {
		ix.members[strings.ToLower(strings.TrimSpace(m.Email))] = m.UserID
	}
	for name, ids := range md.lookupIDs() {
		set := make(map[int64]bool, len(ids))
		for _, id := range ids {
			set[id] = true
		}
		ix.lookups[name] = set
	}
	for _, cf := range md.CustomFields {
		if ix.custom[cf.Entity] == nil {
			ix.custom[cf.Entity] = make(map[string]CustomField)
		}
		ix.custom[cf.Entity][cf.Key] = cf
	}
	return ix
}

func (md *Metadata) MemberID(email string) (string, bool) {
	for _, m := range md.Members {
		if strings.EqualFold(strings.TrimSpace(m.Email), strings.TrimSpace(email)) {
			return m.UserID, true
		}
	}
	return "", false
}
