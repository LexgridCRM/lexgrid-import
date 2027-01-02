package importer

import (
	"strings"
	"time"

	"github.com/LexgridCRM/lexgrid-import/internal/models"
)

func splitSubtask(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if rest, ok := strings.CutPrefix(s, "[ ]"); ok {
		return strings.TrimSpace(rest), false
	}
	if len(s) >= 3 && strings.EqualFold(s[:3], "[x]") {
		return strings.TrimSpace(s[3:]), true
	}
	return s, false
}

func splitReminder(s string) (string, time.Time, bool) {
	kind, at, _ := strings.Cut(strings.TrimSpace(s), " ")
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(at))
	return kind, t, err == nil && (kind == "email" || kind == "popup")
}

type Audit struct {
	CreatedBy *string    `csv:"created_by" validate:"omitempty,email" member:"true"`
	CreatedAt *time.Time `csv:"created_at"`
	UpdatedAt *time.Time `csv:"updated_at"`
}

type AddressCols struct {
	Address     *string `csv:"address" validate:"omitempty,max=200"`
	Address2    *string `csv:"address2" validate:"omitempty,max=200"`
	City        *string `csv:"city" validate:"omitempty,max=50"`
	State       *string `csv:"state" validate:"omitempty,max=50"`
	Zipcode     *string `csv:"zipcode" validate:"omitempty,max=10"`
	County      *string `csv:"county" validate:"omitempty,max=50"`
	Country     *string `csv:"country" validate:"omitempty,iso3166_1_alpha2"`
	AddressType *string `csv:"address_type" validate:"omitempty,oneof=home work mailing billing"`
}

type SocialCols struct {
	LinkedInURL  *string `csv:"linkedin_url" validate:"omitempty,url,max=255"`
	FacebookURL  *string `csv:"facebook_url" validate:"omitempty,url,max=255"`
	InstagramURL *string `csv:"instagram_url" validate:"omitempty,url,max=255"`
	XURL         *string `csv:"x_url" validate:"omitempty,url,max=255"`
}

type CompanyRow struct {
	Ref              string   `csv:"ref" validate:"required,max=255"`
	ParentCompanyRef *string  `csv:"parent_company_ref" validate:"omitempty,max=255" ref:"companies"`
	Name             string   `csv:"name" validate:"required,max=100"`
	PrimaryPhone     *string  `csv:"primary_phone" validate:"omitempty,e164"`
	SecondaryPhone   *string  `csv:"secondary_phone" validate:"omitempty,e164"`
	Fax              *string  `csv:"fax" validate:"omitempty,e164"`
	Website          *string  `csv:"website" validate:"omitempty,url"`
	Email            *string  `csv:"email" validate:"omitempty,email"`
	PrivateNotes     *string  `csv:"private_notes" validate:"omitempty,max=2000"`
	Tags             []string `csv:"tags" validate:"omitempty,dive,max=50"`
	AddressCols
	SocialCols
	Audit
	Custom map[string]string `csv:"cf.*"`
}

type PersonCols struct {
	HomePhone             *string      `csv:"home_phone" validate:"omitempty,e164"`
	WorkPhone             *string      `csv:"work_phone" validate:"omitempty,e164"`
	OtherPhones           []string     `csv:"other_phones" validate:"omitempty,max=10,dive,phone_label"`
	WorkEmail             *string      `csv:"work_email" validate:"omitempty,email"`
	Sex                   *string      `csv:"sex" validate:"omitempty,oneof=male female other"`
	DateOfBirth           *models.Date `csv:"date_of_birth"`
	JobTitle              *string      `csv:"job_title" validate:"omitempty,max=100"`
	SpouseName            *string      `csv:"spouse_name" validate:"omitempty,max=100"`
	NextOfKin             *string      `csv:"next_of_kin" validate:"omitempty,max=100"`
	BusinessEIN           *string      `csv:"business_ein" validate:"omitempty,ein"`
	BusinessType          *string      `csv:"business_type" validate:"omitempty,max=200"`
	SSN                   *string      `csv:"ssn" validate:"omitempty,ssn"`
	EmergencyContactName  *string      `csv:"emergency_contact_name" validate:"omitempty,max=100"`
	EmergencyContactPhone *string      `csv:"emergency_contact_phone" validate:"omitempty,e164"`
	EmergencyRelationship *string      `csv:"emergency_contact_relationship" validate:"omitempty,max=50"`
	TimeZone              *string      `csv:"time_zone" validate:"omitempty,max=50"`
	PassportNumber        *string      `csv:"passport_number" validate:"omitempty,max=9,alphanum"`
	DriversLicense        *string      `csv:"drivers_license" validate:"omitempty,max=15,alphanum"`
	TaxID                 *string      `csv:"tax_id" validate:"omitempty,ssn|ein"`
	Aliases               []string     `csv:"aliases" validate:"omitempty,dive,max=100"`
	Language              []string     `csv:"language" validate:"omitempty,dive,max=50"`
	PreferredContact      *string      `csv:"preferred_contact_method" validate:"omitempty,oneof=email phone text"`
}

type ContactRow struct {
	Ref              string       `csv:"ref" validate:"required,max=255"`
	FirstName        string       `csv:"first_name" validate:"required,max=50"`
	MiddleName       *string      `csv:"middle_name" validate:"omitempty,max=50"`
	LastName         string       `csv:"last_name" validate:"required,max=50"`
	Phone            *string      `csv:"phone" validate:"omitempty,e164"`
	Fax              *string      `csv:"fax" validate:"omitempty,e164"`
	Email            *string      `csv:"email" validate:"omitempty,email"`
	Website          *string      `csv:"website" validate:"omitempty,url,max=255"`
	CompanyName      *string      `csv:"company_name" validate:"omitempty,max=100"`
	PrivateNotes     *string      `csv:"private_notes" validate:"omitempty,max=5000"`
	IndustryID       *int64       `csv:"industry_id" validate:"omitempty,gt=0" lookup:"industries" name:"industry"`
	Budget           *int64       `csv:"budget"`
	LastContactDate  *models.Date `csv:"last_contact_date"`
	NextFollowUpDate *models.Date `csv:"next_follow_up_date"`
	SourceID         *int64       `csv:"source_id" validate:"omitempty,gt=0" lookup:"referralSources" name:"source"`
	GroupIDs         []int64      `csv:"group_ids" validate:"omitempty,dive,gt=0" lookup:"contactGroups" name:"groups"`
	Tags             []string     `csv:"tags" validate:"omitempty,dive,max=50"`
	PersonCols
	AddressCols
	SocialCols
	Audit
	Custom map[string]string `csv:"cf.*"`
}

type LeadRow struct {
	Ref               string       `csv:"ref" validate:"required,max=255"`
	LeadType          string       `csv:"lead_type" validate:"required,oneof=contact company"`
	FirstName         *string      `csv:"first_name" validate:"required_if=LeadType contact,omitempty,max=50"`
	MiddleName        *string      `csv:"middle_name" validate:"omitempty,max=50"`
	LastName          *string      `csv:"last_name" validate:"required_if=LeadType contact,omitempty,max=50"`
	CompanyName       *string      `csv:"company_name" validate:"required_if=LeadType company,omitempty,max=100"`
	Status            string       `csv:"status" validate:"required,oneof=new contacted qualified converted closed"`
	Phone             *string      `csv:"phone" validate:"omitempty,e164"`
	SecondaryPhone    *string      `csv:"secondary_phone" validate:"excluded_unless=LeadType company,omitempty,e164"`
	Fax               *string      `csv:"fax" validate:"omitempty,e164"`
	Email             *string      `csv:"email" validate:"omitempty,email"`
	Website           *string      `csv:"website" validate:"omitempty,url,max=255"`
	PrivateNotes      *string      `csv:"private_notes" validate:"omitempty,max=5000"`
	LeadDetails       string       `csv:"lead_details" validate:"omitempty,max=5000"`
	MatterDescription *string      `csv:"matter_description" validate:"omitempty,max=5000"`
	ReferredBy        *string      `csv:"referred_by" validate:"omitempty,max=100"`
	SourceID          *int64       `csv:"source_id" validate:"omitempty,gt=0" lookup:"referralSources" name:"source"`
	PracticeAreaID    *int64       `csv:"practice_area_id" validate:"omitempty,gt=0" lookup:"practiceAreas" name:"practice_area"`
	SubPracticeID     *int64       `csv:"sub_practice_area_id" validate:"omitempty,gt=0" lookup:"subPracticeAreas" name:"sub_practice_area"`
	PotentialValue    *float64     `csv:"potential_value" validate:"omitempty,gte=0"`
	AssignedTo        []string     `csv:"assigned_to" validate:"omitempty,dive,email" member:"true"`
	Tags              []string     `csv:"tags" validate:"omitempty,dive,max=50"`
	DateAdded         *models.Date `csv:"date_added"`
	IncidentDate      *models.Date `csv:"incident_date" validate:"required_with=MotorVehicle HurtAtWork"`
	MotorVehicle      bool         `csv:"motor_vehicle"`
	HurtAtWork        bool         `csv:"hurt_at_work"`
	PersonCols
	AddressCols
	SocialCols
	Audit
	Custom map[string]string `csv:"cf.*"`
}

type MatterRow struct {
	Ref             string       `csv:"ref" validate:"required,max=255"`
	Title           string       `csv:"title" validate:"required,max=300"`
	MatterNumber    *string      `csv:"matter_number" validate:"omitempty,max=50"`
	Description     *string      `csv:"description" validate:"omitempty,max=10000"`
	BillingMethod   string       `csv:"billing_method" validate:"required,oneof=mix hourly flat contingency unknown"`
	ContingencyRate *float64     `csv:"contingency_rate" validate:"omitempty,gte=0,lte=99.99"`
	FeeAmount       *float64     `csv:"fee_amount" validate:"omitempty,gte=0"`
	PracticeAreaID  *int64       `csv:"practice_area_id" validate:"omitempty,gt=0" lookup:"practiceAreas" name:"practice_area"`
	SubPracticeID   *int64       `csv:"sub_practice_area_id" validate:"omitempty,gt=0" lookup:"subPracticeAreas" name:"sub_practice_area"`
	MatterStageID   *int64       `csv:"matter_stage_id" validate:"omitempty,gt=0" lookup:"matterStages" name:"matter_stage"`
	OfficeID        *int64       `csv:"office_id" validate:"omitempty,gt=0" lookup:"offices" name:"office"`
	Status          string       `csv:"status" validate:"omitempty,oneof=open pending closed archived"`
	DateOpened      *models.Date `csv:"date_opened"`
	DateClosed      *models.Date `csv:"date_closed" validate:"required_if=Status closed,excluded_if=Status open,excluded_if=Status pending"`
	IncidentDate    *models.Date `csv:"incident_date"`
	Tags            []string     `csv:"tags" validate:"omitempty,dive,max=50"`
	Audit
	Custom map[string]string `csv:"cf.*"`
}

type MatterPartyRow struct {
	Ref             string  `csv:"ref" validate:"required,max=255"`
	MatterRef       string  `csv:"matter_ref" validate:"required,max=255" ref:"matters"`
	ContactRef      *string `csv:"contact_ref" validate:"required_without=CompanyRef,excluded_with=CompanyRef,omitempty,max=255" ref:"contacts"`
	CompanyRef      *string `csv:"company_ref" validate:"required_without=ContactRef,excluded_with=ContactRef,omitempty,max=255" ref:"companies"`
	Role            string  `csv:"role" validate:"required,oneof=client co_client co_counsel opposing_party opposing_counsel witness expert insurer beneficiary guardian executor trustee petitioner victim referral_source other"`
	CustomRoleLabel *string `csv:"custom_role_label" validate:"required_if=Role other,omitempty,max=100"`
	Notes           *string `csv:"notes" validate:"omitempty,max=1000"`
}

type MatterStaffRow struct {
	Ref       string   `csv:"ref" validate:"required,max=255"`
	MatterRef string   `csv:"matter_ref" validate:"required,max=255" ref:"matters"`
	Member    string   `csv:"member" validate:"required,email" member:"true"`
	Fee       *float64 `csv:"fee" validate:"omitempty,gte=0"`
	IsPrimary bool     `csv:"is_primary"`
}

type StageHistoryRow struct {
	Ref         string     `csv:"ref" validate:"required,max=255"`
	MatterRef   string     `csv:"matter_ref" validate:"required,max=255" ref:"matters"`
	StageID     int64      `csv:"stage_id" validate:"required,gt=0" lookup:"matterStages" name:"stage"`
	Description *string    `csv:"description" validate:"omitempty,max=1000"`
	CreatedAt   *time.Time `csv:"created_at"`
}

type TaskRow struct {
	Ref         string       `csv:"ref" validate:"required,max=255"`
	MatterRef   *string      `csv:"matter_ref" validate:"omitempty,max=255,excluded_with=LeadRef" ref:"matters"`
	LeadRef     *string      `csv:"lead_ref" validate:"omitempty,max=255,excluded_with=MatterRef" ref:"leads"`
	Title       string       `csv:"title" validate:"required,max=200"`
	Description *string      `csv:"description" validate:"omitempty,max=2000"`
	Subtasks    []string     `csv:"subtasks" validate:"omitempty,dive,subtask"`
	Priority    string       `csv:"priority" validate:"required,oneof=none low medium high urgent"`
	Status      string       `csv:"status" validate:"required,oneof=incompleted completed"`
	DueDate     *models.Date `csv:"due_date"`
	AssignedTo  []string     `csv:"assigned_to" validate:"omitempty,dive,email" member:"true"`
	CompletedBy *string      `csv:"completed_by" validate:"omitempty,email" member:"true"`
	CompletedAt *time.Time   `csv:"completed_at"`
	Reminders   []string     `csv:"reminders" validate:"omitempty,dive,reminder"`
	Tags        []string     `csv:"tags" validate:"omitempty,dive,max=50"`
	Audit
}

type EventRow struct {
	Ref         string    `csv:"ref" validate:"required,max=255"`
	MatterRef   *string   `csv:"matter_ref" validate:"omitempty,max=255" ref:"matters"`
	LeadRef     *string   `csv:"lead_ref" validate:"omitempty,max=255" ref:"leads"`
	ContactRef  *string   `csv:"contact_ref" validate:"omitempty,max=255" ref:"contacts"`
	Title       string    `csv:"title" validate:"required,max=200"`
	Description *string   `csv:"description" validate:"omitempty,max=5000"`
	Location    *string   `csv:"location" validate:"omitempty,max=255"`
	StartTime   time.Time `csv:"start_time" validate:"required"`
	EndTime     time.Time `csv:"end_time" validate:"required,gtefield=StartTime"`
	Status      *string   `csv:"status" validate:"omitempty,oneof=confirmed tentative cancelled"`
	EventTypeID *int64    `csv:"event_type_id" validate:"omitempty,gt=0" lookup:"eventTypes" name:"event_type"`
	OfficeID    *int64    `csv:"office_id" validate:"omitempty,gt=0" lookup:"offices" name:"office"`
	StaffAttend []string  `csv:"staff_attend" validate:"omitempty,dive,email" member:"true"`
	Private     bool      `csv:"private"`
	AllDay      bool      `csv:"all_day"`
	Repeat      *string   `csv:"repeat" validate:"omitempty,oneof=daily weekly monthly yearly"`
	RepeatNum   *int64    `csv:"repeat_num" validate:"required_with=Repeat,omitempty,gt=0,lte=365"`
	Reminders   []string  `csv:"reminders" validate:"omitempty,dive,reminder"`
	Tags        []string  `csv:"tags" validate:"omitempty,dive,max=50"`
	Audit
}

type NoteRow struct {
	Ref        string   `csv:"ref" validate:"required,max=255"`
	MatterRef  *string  `csv:"matter_ref" validate:"omitempty,max=255" ref:"matters"`
	ContactRef *string  `csv:"contact_ref" validate:"omitempty,max=255" ref:"contacts"`
	CompanyRef *string  `csv:"company_ref" validate:"omitempty,max=255" ref:"companies"`
	LeadRef    *string  `csv:"lead_ref" validate:"omitempty,max=255" ref:"leads"`
	TaskRef    *string  `csv:"task_ref" validate:"omitempty,max=255" ref:"tasks"`
	Name       string   `csv:"name" validate:"required,max=200"`
	Note       string   `csv:"note" validate:"required,max=5000"`
	Private    bool     `csv:"private"`
	Tags       []string `csv:"tags" validate:"omitempty,dive,max=50"`
	Audit
}
