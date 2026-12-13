package agent

import (
	"slices"
	"strings"
	"testing"

	"github.com/LLLin000/AsterUI/tokens"
	"github.com/egoist/mygo/ui"
)

func partIDs(parts []TurnPart) []string {
	ids := make([]string, len(parts))
	for i, p := range parts {
		ids[i] = p.ID
	}
	return ids
}

func TestUpsertPartInsertAndOrder(t *testing.T) {
	turn := NewTurnModel("t1", false, "")
	if turn.Parts == nil || len(turn.Parts.Peek()) != 0 {
		t.Fatalf("expected empty Parts signal, got %v", turn.Parts.Peek())
	}
	turn.UpsertPart(TurnPart{ID: "a", Kind: PartScene, Size: "large"})
	turn.UpsertPart(TurnPart{ID: "b", Kind: PartInlineViz, Size: "small"})
	turn.UpsertPart(TurnPart{Kind: PartCustom}) // no ID: always appends
	turn.UpsertPart(TurnPart{Kind: PartCustom})

	parts := turn.Parts.Peek()
	if len(parts) != 4 {
		t.Fatalf("expected 4 parts, got %d (%v)", len(parts), partIDs(parts))
	}
	if got := partIDs(parts); !slices.Equal(got, []string{"a", "b", "", ""}) {
		t.Fatalf("part order = %v, want [a b  ]", got)
	}
	if parts[0].Kind != PartScene || parts[1].Kind != PartInlineViz {
		t.Fatalf("kinds = %v/%v, want scene/inline-viz", parts[0].Kind, parts[1].Kind)
	}
}

func TestUpsertPartUpdateInPlace(t *testing.T) {
	turn := NewTurnModel("t1", false, "")
	turn.UpsertPart(TurnPart{ID: "a", Size: "small", Render: func() {}})
	turn.UpsertPart(TurnPart{ID: "b", Size: "small", Render: func() {}})
	turn.UpsertPart(TurnPart{ID: "c", Size: "large"})
	before := turn.Parts.Peek()

	turn.UpsertPart(TurnPart{ID: "b", Kind: PartInlineViz, Size: "medium", Render: func() {}})

	parts := turn.Parts.Peek()
	if len(parts) != 3 {
		t.Fatalf("expected 3 parts after in-place update, got %d (%v)", len(parts), partIDs(parts))
	}
	if got := partIDs(parts); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("part order = %v, want [a b c]", got)
	}
	if parts[1].Kind != PartInlineViz || parts[1].Size != "medium" {
		t.Fatalf("updated part = %+v, want inline-viz/medium", parts[1])
	}
	if parts[0].Size != "small" || parts[2].Size != "large" {
		t.Fatalf("sibling parts clobbered: %+v", parts)
	}
	if before[1].Size != "small" {
		t.Fatalf("UpsertPart mutated the previous slice: %+v", before[1])
	}
}

func indexOfText(texts []string, want string) int {
	return slices.IndexFunc(texts, func(s string) bool { return strings.Contains(s, want) })
}

func countText(texts []string, want string) int {
	n := 0
	for _, x := range texts {
		if strings.Contains(x, want) {
			n++
		}
	}
	return n
}

func TestAssistantTurnPartsRenderAndUpdate(t *testing.T) {
	tok := tokens.LightTokens()
	turn := NewTurnModel("t1", false, "")
	turn.Done.Set(true)
	turn.EmbedView = func() { ui.Text("embed-view") }

	textPart := func(label string) func() {
		return func() { ui.Text(label) }
	}
	turn.UpsertPart(TurnPart{ID: "small-a", Kind: PartInlineViz, Size: "small", Render: textPart("part-small-a")})
	turn.UpsertPart(TurnPart{ID: "small-b", Kind: PartInlineViz, Size: "small", Render: textPart("part-small-b")})
	turn.UpsertPart(TurnPart{ID: "big", Kind: PartScene, Size: "large", Render: textPart("part-large")})

	tt := ui.NewTesterWith(func() {
		AssistantTurn(tok, turn, TurnOptions{StaticOrb: true})
	}, 760, 480, ui.TesterOptions{})
	tt.Frame()

	for _, want := range []string{"part-small-a", "part-small-b", "part-large", "embed-view"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q rendered, got %v", want, tt.Texts())
		}
	}
	texts := tt.Texts()
	ia, ib, ic, ie := indexOfText(texts, "part-small-a"), indexOfText(texts, "part-small-b"),
		indexOfText(texts, "part-large"), indexOfText(texts, "embed-view")
	if ia+1 > ib || ib+1 > ic || ic+1 > ie {
		t.Fatalf("parts out of order a=%d b=%d large=%d embed=%d: %v", ia, ib, ic, ie, texts)
	}
	turn.UpsertPart(TurnPart{ID: "small-b", Kind: PartInlineViz, Size: "small", Render: textPart("part-small-b2")})
	tt.Frame()
	if tt.HasExactText("part-small-b") || !tt.HasExactText("part-small-b2") {
		t.Fatalf("in-place part update did not re-render: %v", tt.Texts())
	}
	texts = tt.Texts()
	if n := countText(texts, "part-small-a"); n != 1 {
		t.Fatalf("part-small-a rendered %d times, want 1: %v", n, texts)
	}
	if n := countText(texts, "part-large"); n != 1 {
		t.Fatalf("part-large rendered %d times, want 1: %v", n, texts)
	}
	if n := countText(texts, "part-small-b2"); n != 1 {
		t.Fatalf("part-small-b2 rendered %d times, want 1: %v", n, texts)
	}
}
