package core

// Field names shared by the storage adapter, the migrations and the seed.
// They are the column names of the PocketBase collections.
const (
	FieldName           = "name"
	FieldAliases        = "aliases"
	FieldDomains        = "domains"
	FieldEmailDomains   = "email_domains"
	FieldPhrase         = "phrase"
	FieldPattern        = "pattern"
	FieldSource         = "source"
	FieldBadHits        = "bad_hits"
	FieldOtherHits      = "other_hits"
	FieldWeight         = "weight"
	FieldWeightOverride = "weight_override"
	FieldIsActive       = "is_active"
	FieldWeightsUpdated = "weights_updated_at"
	FieldReview         = "review"
	FieldPlatformName   = "platform_name"
	FieldPlatform       = "platform"
	FieldLink           = "link"
	FieldReceivedText   = "received_text"
	FieldOutcome        = "outcome"
	FieldPatterns       = "patterns"
	FieldStory          = "story"
	FieldContact        = "contact"
	FieldConsent        = "consent"
	FieldOtherFlag      = "other_flag"
	FieldReporterHash   = "reporter_hash"
	FieldIsCounted      = "is_counted"
	FieldDay            = "day"
	FieldTier           = "tier"
	FieldCount          = "count"
	FieldInput          = "input"
)

// Tier is how careful the reader should be, never a verdict about a company.
type Tier string

const (
	TierCaution  Tier = "caution"
	TierMixed    Tier = "mixed"
	TierPositive Tier = "positive"
)

// Pattern groups red-flag phrases that mean the same thing.
type Pattern string

const (
	PatternPayFirst      Pattern = "pay_first"
	PatternSensitiveData Pattern = "sensitive_data"
	PatternRunCode       Pattern = "run_code"
	PatternChatOnly      Pattern = "chat_only"
	PatternFreeEmail     Pattern = "free_email"
	PatternSoldAccount   Pattern = "sold_account"
	PatternFakeLogin     Pattern = "fake_login"
	PatternFakeCheck     Pattern = "fake_check"
	PatternTaskScam      Pattern = "task_scam"
	PatternMoneyMule     Pattern = "money_mule"
	PatternTooGood       Pattern = "too_good"
	PatternUrgency       Pattern = "urgency"
	PatternUnsolicited   Pattern = "unsolicited"
	PatternTooFast       Pattern = "too_fast"
	PatternVagueJob      Pattern = "vague_job"
)

// Patterns lists every pattern: the seven from the community data first,
// then the ones from docs/data/remote-job-scam-indicators.json.
var Patterns = []Pattern{
	PatternPayFirst, PatternSensitiveData, PatternRunCode, PatternChatOnly,
	PatternFreeEmail, PatternSoldAccount, PatternFakeLogin,
	PatternFakeCheck, PatternTaskScam, PatternMoneyMule, PatternTooGood,
	PatternUrgency, PatternUnsolicited, PatternTooFast, PatternVagueJob,
}

// Outcome is how a member's experience ended.
type Outcome string

const (
	OutcomePaid      Outcome = "paid"
	OutcomeNotPaid   Outcome = "not_paid"
	OutcomeInProcess Outcome = "in_process"
	OutcomeStopped   Outcome = "stopped"
)

// Review is where a red-flag phrase stands with the team. Only approved
// phrases are looked for in a check.
type Review string

const (
	// ReviewPending is a phrase suggested from the reports, waiting for the
	// team.
	ReviewPending Review = "pending"
	// ReviewApproved is a phrase checks look for: from the seed, added by
	// the team, or a suggestion the team approved.
	ReviewApproved Review = "approved"
	// ReviewRejected is a suggestion the team turned down; it is never
	// suggested again.
	ReviewRejected Review = "rejected"
)

// Keyword is a red-flag phrase, lowercase, Indonesian or English.
type Keyword struct {
	ID     string
	Phrase string
	// Pattern is empty for a suggestion whose reports ticked no pattern.
	Pattern Pattern
	Review  Review
	Weight  float64
	// WeightOverride is set by the team in the admin panel. Zero means unset;
	// to silence a phrase the team turns IsActive off instead.
	WeightOverride float64
	IsActive       bool
}

// EffectiveWeight is the override when the team set one, else the weight
// computed from the reports.
func (k Keyword) EffectiveWeight() float64 {
	if k.WeightOverride != 0 {
		return k.WeightOverride
	}
	return k.Weight
}

// Platform is a known remote-work platform or company.
type Platform struct {
	ID           string
	Name         string
	Aliases      []string
	Domains      []string
	EmailDomains []string
}

// ReportStats counts the counted reports about one platform, one report per
// reporter.
type ReportStats struct {
	Paid      int
	NotPaid   int
	InProcess int
	Stopped   int
}

func (s ReportStats) Total() int {
	return s.Paid + s.NotPaid + s.InProcess + s.Stopped
}

func (s ReportStats) SharePaid() float64 {
	if s.Total() == 0 {
		return 0
	}
	return float64(s.Paid) / float64(s.Total())
}

func (s ReportStats) ShareNotPaid() float64 {
	if s.Total() == 0 {
		return 0
	}
	return float64(s.NotPaid) / float64(s.Total())
}

// Step is one thing the reader should do, with the checkable reason behind it.
type Step struct {
	Do  string
	Why string
}

// CheckResult is the recommendation shown on the result screen.
type CheckResult struct {
	Tier   Tier
	Label  string
	Advice string
	Steps  []Step
	Basis  string
	// ShowAltJobs shows the link to the vacancies on idnremote.com.
	ShowAltJobs bool
}

// Report is a member's experience with a vacancy. It is never shown to the
// public; the team reads it in the admin panel.
type Report struct {
	PlatformName string
	// PlatformID is the recognized platform, empty when none.
	PlatformID   string
	Link         string
	ReceivedText string
	Outcome      Outcome
	Patterns     []Pattern
	// OtherFlag is what the member met that is not in the pattern list.
	OtherFlag string
	Story     string
	Contact   string
	// ReporterHash is a salted hash of the IP and user agent, to count one
	// reporter once. The raw IP is never stored.
	ReporterHash string
	IsCounted    bool
}
