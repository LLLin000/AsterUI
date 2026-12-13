# AsterUI

A calm, museum-grade **90/10 monochrome paper** UI toolkit for native desktop and mobile Go applications built directly on [`github.com/egoist/mygo`](https://github.com/egoist/mygo) (`v1.0.0-beta.4`) Signals.

## Design Philosophy

- **90/10 Monochrome Paper Hierarchy** — 90% neutral paper surfaces (`Canvas`, `Surface`, `Elevated`, `RecessedWell`) paired with 10% restrained ink (`Accent`) for primary actions, active selections, and focus states.
- **Strict 4px Spacing Grid** — Every margin, padding, gap, and control height snaps to multiples of `4px` (`Spacing4..48`, `Space(n)`), scaled cleanly across `Compact`, `Default`, and `Comfortable` density tiers.
- **Four Corner Radii & Concentric Nesting** — `ControlRadius` (`6px`), `PanelRadius` (`12px`), `DialogRadius` (`14px`), and `PillRadius` (`999px`) with `ConcentricRadius` helpers for nested surfaces.
- **Four-Tier Oklab Motion** — `Instant` (`60ms`), `Snappy` (`160ms` critically damped spring), `Fluid` (`220ms` spring), and `Hero` (`260ms`), all Oklab-interpolated and `ReduceMotion`-aware.
- **Fine-Grained Signals** — Zero virtual-DOM diffing and zero untracked reads; every widget binds directly to MyGo `ui.Signal[T]` primitives.

## Package Map

| Package | Purpose |
|---|---|
| `tokens` | 90/10 paper palettes (`PresetPaper`, `PresetZinc`, `PresetWarm`), 4px spacing grid, density tiers, typography scale, categorical scientific palettes, and `ui.Theme` builders |
| `motion` | 4-tier Oklab spring/ease tokens, `ReduceMotion` gating, `SharedPillTransition`, `NumericRoll`, `TactilePress`, and edge fades |
| `icons/lucide` | Full Lucide SVG icon set lazily parsed via `ui.MustParseSVG` |
| `components` | Core Signals controls (`Button`, `IconButton`, `Badge`, `Checkbox`, `Switch`, `Slider`, `TextBox`, `NumberInput`, `Select`, `TagInput`, `Tabs`, `Breadcrumbs`, `Spinner`, `Collapsible`), overlays (`Dialog`, `AlertDialog`, `Popover`, `Tooltip`, `Toasts`), and data views (`List`, `Table`, `Tree`, `Split`, `Sidebar`, `SettingsGroup`) |
| `craft` | Signature high-craft primitives (`ElevationCard`, `TopLitBorder`, `RecessedWell`, `SharedPill`, `NumericRoll`, `ScrubNumber`, `ListItem` with `HoverEndSlot`, `FilterBar`, `SidePeek`, safe-triangle `ContextMenu`, and `402×874` mobile spec components) |
| `agent` | Reusable AI agent conversation & harness primitives (`UserBubble`, `AssistantTurn` with `markdown.Stream`, `Trajectory`, `ApprovalCard`, `Composer`, `EffortPicker`, `UsageBar`, `CitationBar`, `SummaryCard`, `WriteOnlySecretField`) |
| `gallery` | Reusable 5-section showcase (`gallery.App`) covering Tokens, Craft, Controls, Data & Overlays, and Mobile `402×874` Spec |

## Installation

```bash
go get github.com/LLLin000/asterui
```

## Run the Gallery

```bash
go run ./cmd/gallery
```

Build the static WebAssembly Gallery into `dist/web/` (via `mygo.json`):

```bash
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.4 build -platform web
```

Deterministic environment overrides for previewing or testing specific views:

```bash
ASTERUI_GALLERY_SECTION=craft ASTERUI_GALLERY_DARK=1 go run ./cmd/gallery
```

## Verification

```bash
go vet ./...
go build ./...
go test -count=1 ./...
```

## License

See [LICENSE](LICENSE) and [icons/lucide/LICENSE](icons/lucide/LICENSE).
