package craft

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/AsterUI/icons/lucide"
	"github.com/LLLin000/AsterUI/tokens"
)

func TestMutabilityKind(t *testing.T) {
	if !MutabilityScientificLocked.IsLocked() {
		t.Fatal("expected MutabilityScientificLocked.IsLocked() to be true")
	}
	for _, m := range []MutabilityKind{
		MutabilityParamEditable,
		MutabilityPresentationEditable,
		MutabilityStructureEditable,
	} {
		if m.IsLocked() {
			t.Fatalf("expected %q.IsLocked() to be false", m)
		}
	}
	if MutabilityScientificLocked != "scientific_locked" ||
		MutabilityParamEditable != "param_editable" ||
		MutabilityPresentationEditable != "presentation_editable" ||
		MutabilityStructureEditable != "structure_editable" {
		t.Fatal("MutabilityKind string values drifted from contract")
	}
}

func TestAuthoringPrimitivesLightAndDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			tileClicks := 0
			customClicks := 0
			actionClicks := map[string]int{}
			controlClicks := 0

			tt := ui.NewTesterWith(func() {
				tok := tokens.TokensFor(tokens.PresetPaper, dark, true)
				ui.Column().Style(
					s.Width(640),
					s.Padding(float32(tok.Spacing16)),
					s.Gap(float32(tok.Spacing16)),
					tokens.CanvasStyle(tok),
				).Children(func() {
					ComponentPickerTile(
						tok,
						"tile-l3",
						"96 孔板布局",
						"按分组与浓度自动排布",
						"L3",
						"内置",
						lucide.Layers(),
						false,
						func() { tileClicks++ },
					)

					ComponentPickerTile(
						tok,
						"tile-custom",
						"我的 Western 模板",
						"含内参对照与条带校准",
						"L2",
						"Custom",
						lucide.Component(),
						true,
						func() { customClicks++ },
					)

					// Minimal edge case: nil icon, empty subtitle/tier/origin.
					ComponentPickerTile(
						tok,
						"tile-minimal",
						"基础步骤块",
						"",
						"",
						"",
						nil,
						false,
						nil,
					)

					InspectorSection(tok, "sec-params", "实验参数", "3 项", func() {
						InspectorFieldRow(tok, "row-locked", "细胞接种密度", "受方案基准保护", MutabilityScientificLocked, func() {
							ui.Text("1×10⁵ /mL").Label("ctrl-locked").Style(
								s.FontSize(float32(tok.TextData)),
								s.FontFeatures("tnum"),
								s.TextColor(tok.TextMuted),
							)
						})
						InspectorFieldRow(tok, "row-param", "孵育温度", "可按实际条件调整", MutabilityParamEditable, func() {
							ui.ButtonBase().Label("ctrl-temp").OnClick(func() { controlClicks++ }).Style(
								s.Padding(float32(tok.Spacing4), float32(tok.Spacing8)),
								s.Radius(float32(tok.ControlRadius)),
								s.Background(tok.Elevated),
							).Children(func() {
								ui.Text("37 °C").Style(s.FontSize(float32(tok.TextData)), s.TextColor(tok.Text))
							})
						})
						InspectorDivider(tok)
						InspectorFieldRow(tok, "row-pres", "图例位置", "", MutabilityPresentationEditable, func() {
							ui.Text("底部").Style(s.FontSize(float32(tok.TextData)), s.TextColor(tok.TextMuted))
						})
						InspectorFieldRow(tok, "row-struct", "子步骤顺序", "", MutabilityStructureEditable, nil)
					})

					InspectorActionStrip(tok, []InspectorAction{
						{Key: "act-param", Label: "编辑参数", Icon: lucide.SlidersHorizontal(), Primary: true, OnClick: func() { actionClicks["param"]++ }},
						{Key: "act-layout", Label: "编辑布局", Icon: lucide.Layers(), Tone: InspectorActionTonal, OnClick: func() { actionClicks["layout"]++ }},
						{Key: "act-struct", Label: "编辑内部结构", Icon: lucide.Pencil(), Tone: InspectorActionTonal, OnClick: func() { actionClicks["struct"]++ }},
						{Key: "act-ai", Label: "让 AI 修改", Icon: lucide.Sparkles(), Tone: InspectorActionCobalt, OnClick: func() { actionClicks["ai"]++ }},
						{Key: "act-save", Label: "保存为我的组件", Icon: lucide.Bookmark(), Tone: InspectorActionGhost, OnClick: func() { actionClicks["save"]++ }},
						{Key: "act-disabled", Label: "已禁用", Tone: InspectorActionGhost, Disabled: true, OnClick: func() { actionClicks["disabled"]++ }},
					})

					// Empty strip edge case.
					InspectorActionStrip(tok, nil)
				})
			}, 720, 760, ui.TesterOptions{Dark: dark})

			assertNoUntracked(t, tt)

			// Picker tiles rendered.
			for _, want := range []string{"96 孔板布局", "L3", "内置", "我的 Western 模板", "L2", "Custom", "基础步骤块"} {
				if !tt.HasText(want) {
					t.Fatalf("missing picker text %q in %v", want, tt.Texts())
				}
			}
			if err := tt.Click("96 孔板布局"); err != nil {
				t.Fatalf("Click tile-l3: %v", err)
			}
			if err := tt.Click("我的 Western 模板"); err != nil {
				t.Fatalf("Click tile-custom: %v", err)
			}
			if tileClicks != 1 || customClicks != 1 {
				t.Fatalf("tileClicks=%d customClicks=%d, want 1, 1", tileClicks, customClicks)
			}

			// Inspector section & locked badge.
			if !tt.HasText("实验参数") || !tt.HasText("3 项") {
				t.Fatalf("missing inspector header texts in %v", tt.Texts())
			}
			if !tt.HasText("已保护") {
				t.Fatalf("expected locked optical badge '已保护' in %v", tt.Texts())
			}
			if _, ok := tt.Find("科学参数已保护"); !ok {
				t.Fatal("missing locked badge accessible label '科学参数已保护'")
			}

			// Horizontal alignment: right-aligned control sits to the right of its label.
			lblRect, ok := tt.Find("细胞接种密度")
			if !ok {
				t.Fatal("missing row-locked label")
			}
			ctrlRect, ok := tt.Find("ctrl-locked")
			if !ok {
				t.Fatal("missing ctrl-locked")
			}
			if ctrlRect.X <= lblRect.X {
				t.Fatalf("control should be right-aligned: label=%+v ctrl=%+v", lblRect, ctrlRect)
			}

			// Interactive control inside InspectorFieldRow.
			if err := tt.Click("ctrl-temp"); err != nil {
				t.Fatalf("Click ctrl-temp: %v", err)
			}
			if controlClicks != 1 {
				t.Fatalf("controlClicks=%d, want 1", controlClicks)
			}

			// Action strip clicks & disabled guard.
			for _, label := range []string{"编辑参数", "编辑布局", "编辑内部结构", "让 AI 修改", "保存为我的组件"} {
				if err := tt.Click(label); err != nil {
					t.Fatalf("Click %q: %v", label, err)
				}
			}
			_ = tt.Click("已禁用")

			if actionClicks["param"] != 1 ||
				actionClicks["layout"] != 1 ||
				actionClicks["struct"] != 1 ||
				actionClicks["ai"] != 1 ||
				actionClicks["save"] != 1 ||
				actionClicks["disabled"] != 0 {
				t.Fatalf("unexpected actionClicks: %+v", actionClicks)
			}
		})
	}
}

func TestInspectorActionStripSingleAccentAndLockedCount(t *testing.T) {
	tt := ui.NewTester(func() {
		tok := tokens.LightTokens()
		ui.Column().Style(s.Width(480), s.Padding(float32(tok.Spacing16)), s.Gap(float32(tok.Spacing12))).Children(func() {
			InspectorSection(tok, "sec-only-editable", "可编辑项", "2 项", func() {
				InspectorFieldRow(tok, "e1", "参数 A", "", MutabilityParamEditable, nil)
				InspectorFieldRow(tok, "e2", "参数 B", "", MutabilityPresentationEditable, nil)
			})
			InspectorActionStrip(tok, []InspectorAction{
				{Key: "p1", Label: "主操作", Primary: true},
				{Key: "p2", Label: "第二主操作", Primary: true},
				{Key: "c1", Label: "钴蓝操作", Tone: InspectorActionCobalt},
			})
		})
	}, 520, 320)

	assertNoUntracked(t, tt)
	if tt.HasText("已保护") {
		t.Fatal("non-locked section should not display '已保护' badge")
	}
	for _, want := range []string{"主操作", "第二主操作", "钴蓝操作"} {
		if !tt.HasText(want) {
			t.Fatalf("missing action %q in %v", want, tt.Texts())
		}
	}
}
