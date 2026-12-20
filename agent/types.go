// Package agent provides reusable AI agent conversation, trajectory, approval
// diff, effort-picker, citation, usage-bar, and write-only credential widgets
// built on MyGo v1.0.0-beta.4 Signals and AsterUI's 90/10 monochrome paper tokens.
//
// Design idioms combine DeepSeek Harness (transcriptView modes, collapseTiming,
// foldedReplies, performanceUsage, write-only credentials) and Onevra's chat
// primitives (Activity/Turn status, EffortPicker, SummaryCard).
package agent

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
)

// ActivityStatus tracks the lifecycle of an agent turn or tool activity.
type ActivityStatus uint8

const (
	StatusRunning ActivityStatus = iota
	StatusWaiting
	StatusCompleted
	StatusFailed
	StatusCancelled
)

func (s ActivityStatus) String() string {
	switch s {
	case StatusRunning:
		return "running"
	case StatusWaiting:
		return "waiting"
	case StatusCompleted:
		return "completed"
	case StatusFailed:
		return "failed"
	case StatusCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// TranscriptViewMode controls how much work-details trajectory is shown.
type TranscriptViewMode string

const (
	TranscriptCompact  TranscriptViewMode = "compact"
	TranscriptStandard TranscriptViewMode = "standard"
	TranscriptDetailed TranscriptViewMode = "detailed"
	TranscriptVerbose  TranscriptViewMode = "verbose"
)

// CollapseTiming selects when a completed turn's trajectory folds.
type CollapseTiming string

const (
	CollapseOnCompletion CollapseTiming = "completion"
	CollapseOnNextInput  CollapseTiming = "next-input"
)

// FoldedReplies controls which assistant replies stay visible in a folded turn.
type FoldedReplies string

const (
	FoldedAll   FoldedReplies = "all"
	FoldedFinal FoldedReplies = "final"
)

// PerformanceUsageMode controls the footer token/cache-hit bar verbosity.
type PerformanceUsageMode string

const (
	UsageCompact  PerformanceUsageMode = "compact"
	UsageDetailed PerformanceUsageMode = "detailed"
)

// EffortLevel selects stepped reasoning effort.
type EffortLevel string

const (
	EffortOff    EffortLevel = "off"
	EffortLow    EffortLevel = "low"
	EffortMedium EffortLevel = "medium"
	EffortHigh   EffortLevel = "high"
)

// EffortLevels returns the ordered stepped choices from Off to High.
func EffortLevels() []EffortLevel {
	return []EffortLevel{EffortOff, EffortLow, EffortMedium, EffortHigh}
}

// Label returns a short human-readable label for EffortLevel.
func (e EffortLevel) Label() string {
	switch e {
	case EffortOff:
		return "Off"
	case EffortLow:
		return "Low"
	case EffortMedium:
		return "Medium"
	case EffortHigh:
		return "High"
	default:
		return string(e)
	}
}

// ActivityItem describes one tool call or reasoning step inside a Turn's trajectory.
type ActivityItem struct {
	ID         string
	ToolName   string
	Action     string
	Detail     string
	Status     ActivityStatus
	DurationMs int64
	Output     string
	Error      string
}

// CitationItem represents a verifiable evidence source URI (doi://, pmid://, source://, asset://).
type CitationItem struct {
	ID    string
	Label string
	URI   string
}

// ApprovalSpec describes a pending write-gate proposal awaiting human decision.
type ApprovalSpec struct {
	InterruptID  string
	URI          string
	ExpectedHash string
	DiffPreview  string
	OldText      string
	NewText      string
	ModeLab      bool
}

// ModelOption describes an available LLM endpoint for the Composer switcher.
type ModelOption struct {
	ID               string
	Label            string
	Provider         string
	SupportsVision   bool
	SupportsThinking bool
}

// AttachmentChip describes a staged file or image attachment in Composer.
type AttachmentChip struct {
	ID        string
	Name      string
	Kind      string // "image" | "pdf" | "file"
	SizeBytes int64
}

// UsageSnapshot captures token, prompt-cache, and budget telemetry for UsageBar.
type UsageSnapshot struct {
	InputTokens      int
	CachedTokens     int
	OutputTokens     int
	ToolSteps        int
	MaxToolSteps     int
	BudgetWarning    bool
	EstimatedCostUSD float64
}

// CacheHitRatio returns CachedTokens / InputTokens in [0, 1].
func (u UsageSnapshot) CacheHitRatio() float64 {
	if u.InputTokens <= 0 || u.CachedTokens <= 0 {
		return 0
	}
	r := float64(u.CachedTokens) / float64(u.InputTokens)
	if r > 1 {
		return 1
	}
	return r
}

// SummaryLine formats a compact token + cache-hit string.
func (u UsageSnapshot) SummaryLine(mode PerformanceUsageMode) string {
	total := u.InputTokens + u.OutputTokens
	if mode == UsageDetailed {
		base := fmt.Sprintf("in %d (cached %d, %.0f%%) · out %d · steps %d/%d",
			u.InputTokens, u.CachedTokens, u.CacheHitRatio()*100, u.OutputTokens, u.ToolSteps, u.MaxToolSteps)
		if u.EstimatedCostUSD > 0 {
			return fmt.Sprintf("%s · ~$%.4f", base, u.EstimatedCostUSD)
		}
		return base
	}
	if u.CachedTokens > 0 {
		return fmt.Sprintf("%d tok · %.0f%% cached", total, u.CacheHitRatio()*100)
	}
	return fmt.Sprintf("%d tok", total)
}

// TurnPartKind selects how a TurnPart renders inside an assistant turn.
type TurnPartKind string

const (
	PartCustom    TurnPartKind = "custom"
	PartScene     TurnPartKind = "scene"
	PartInlineViz TurnPartKind = "inline-viz"
)

// TurnPart is one embedded block in a turn. Size is "small", "inline",
// "medium", or "large" (empty means inline/full width); consecutive
// small parts sit side-by-side. Render makes the part's elements in place.
type TurnPart struct {
	ID     string
	Kind   TurnPartKind
	Size   string
	Render func()
}

// TurnModel holds Signal-backed reactive state for a single conversation turn.
type TurnModel struct {
	ID         string
	Mine       bool
	Text       *ui.Signal[string]
	Thinking   *ui.Signal[string]
	Done       *ui.Signal[bool]
	Expanded   *ui.Signal[bool]
	Activities *ui.Signal[[]ActivityItem]
	Citations  *ui.Signal[[]CitationItem]
	Approval   *ui.Signal[*ApprovalSpec]
	Error      *ui.Signal[string]
	Status     *ui.Signal[ActivityStatus]
	Parts      *ui.Signal[[]TurnPart]
	EmbedView  func()
}

// UpsertPart replaces the part with p.ID in place when one exists, else
// appends p. Empty IDs always append. Sibling parts keep their order.
func (t *TurnModel) UpsertPart(p TurnPart) {
	if t.Parts == nil {
		t.Parts = ui.NewSignalFunc[[]TurnPart](nil, nil)
	}
	next := slices.Clone(t.Parts.Peek())
	replaced := false
	if p.ID != "" {
		for i := range next {
			if next[i].ID == p.ID {
				next[i] = p
				replaced = true
				break
			}
		}
	}
	if !replaced {
		next = append(next, p)
	}
	t.Parts.Set(next)
}

// StarterPrompt defines a clickable scientific quick-start suggestion for WelcomeHero.
type StarterPrompt struct {
	Title    string
	Subtitle string
	Prompt   string
}

// OrbState maps the turn's live status to the matching 3D AsterOrb state.
func (t *TurnModel) OrbState() OrbState {
	if t == nil {
		return OrbIdle
	}
	if t.Approval.Get() != nil {
		return OrbApproval
	}
	if !t.Done.Get() || t.Status.Get() == StatusRunning {
		return OrbThinking
	}
	return OrbIdle
}

// NewTurnModel initializes all reactive signals for a turn.
func NewTurnModel(id string, mine bool, initialText string) *TurnModel {
	st := StatusRunning
	done := false
	if mine {
		st = StatusCompleted
		done = true
	}
	return &TurnModel{
		ID:         id,
		Mine:       mine,
		Text:       ui.NewSignal(initialText),
		Thinking:   ui.NewSignal(""),
		Done:       ui.NewSignal(done),
		Expanded:   ui.NewSignal(!mine),
		Activities: ui.NewSignalFunc[[]ActivityItem](nil, nil),
		Citations:  ui.NewSignalFunc[[]CitationItem](nil, nil),
		Approval:   ui.NewSignal[*ApprovalSpec](nil),
		Error:      ui.NewSignal(""),
		Status:     ui.NewSignal(st),
		Parts:      ui.NewSignalFunc[[]TurnPart](nil, nil),
	}
}
