package asciimation

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestParseFrames(t *testing.T) {
	frames := parseFrames()
	if len(frames) == 0 {
		t.Fatal("parseFrames returned no frames")
	}
	for i, f := range frames {
		if len(f.lines) == 0 {
			t.Errorf("frame %d has no lines", i)
		}
		if len(f.lines) > viewportY {
			t.Errorf("frame %d has %d lines, expected at most %d", i, len(f.lines), viewportY)
		}
	}
}

func TestFrameRender(t *testing.T) {
	yellow := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ffc500"))
	blue := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#174ea6"))

	f := Frame{
		lines:      []string{"Hello, World!"},
		frameCount: 1,
		index:      0,
	}
	rendered := f.Render(yellow, blue)
	if !strings.Contains(rendered, "Hello, World!") {
		t.Error("rendered frame does not contain expected text")
	}
	if !strings.Contains(rendered, "=") {
		t.Error("rendered frame missing border")
	}
}

func TestNewModel(t *testing.T) {
	m := New()
	if m.currentFrame != 0 {
		t.Errorf("expected initial frame 0, got %d", m.currentFrame)
	}
	if m.paused {
		t.Error("expected model to start unpaused")
	}
}

func TestNewDefaultModel(t *testing.T) {
	m := NewDefaultModel()
	if m.Speed != 15 {
		t.Errorf("expected default speed 15, got %d", m.Speed)
	}
	if m.Help.help.Width() != 0 {
		t.Errorf("expected initial help width 0, got %d", m.Help.help.Width())
	}
	if m.Progress.MaxWidth != 65 {
		t.Errorf("expected default progress width 65, got %d", m.Progress.MaxWidth)
	}
}

func TestModelUpdate_Quit(t *testing.T) {
	tests := []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: tea.KeyEsc},
		{Code: 'c', Mod: tea.ModCtrl},
	}

	for _, msg := range tests {
		m := New()
		m.Help = NewHelpModel()

		updated, cmd := m.Update(msg)
		if updated == nil {
			t.Fatal("Update returned nil model")
		}
		if cmd == nil {
			t.Fatalf("expected quit command for key %q, got nil", msg.String())
		}
	}
}

func TestModelUpdate_SpeedControls(t *testing.T) {
	m := New()
	m.Help = NewHelpModel()
	m.Speed = 5

	// Speed up
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	um := updated.(Model)
	if um.Speed != 6 {
		t.Errorf("expected speed 6 after up, got %d", um.Speed)
	}

	// Speed down
	updated, _ = um.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	um = updated.(Model)
	if um.Speed != 5 {
		t.Errorf("expected speed 5 after down, got %d", um.Speed)
	}

	// Speed floor
	um.Speed = 1
	updated, _ = um.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	um = updated.(Model)
	if um.Speed != 1 {
		t.Errorf("expected speed to stay at 1, got %d", um.Speed)
	}
}

func TestModelUpdate_Navigation(t *testing.T) {
	m := New()
	m.Help = NewHelpModel()

	// Forward
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'l', Text: "l"})
	um := updated.(Model)
	if um.currentFrame != 1 {
		t.Errorf("expected frame 1 after right, got %d", um.currentFrame)
	}

	// Back
	updated, _ = um.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	um = updated.(Model)
	if um.currentFrame != 0 {
		t.Errorf("expected frame 0 after left, got %d", um.currentFrame)
	}

	// Can't go below 0
	updated, _ = um.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	um = updated.(Model)
	if um.currentFrame != 0 {
		t.Errorf("expected frame to stay at 0, got %d", um.currentFrame)
	}

	// Jump to end
	updated, _ = um.Update(tea.KeyPressMsg{Code: 'G', Text: "G"})
	um = updated.(Model)
	if um.currentFrame != len(frameSet)-1 {
		t.Errorf("expected last frame, got %d", um.currentFrame)
	}

	// Jump to start
	updated, _ = um.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	um = updated.(Model)
	if um.currentFrame != 0 {
		t.Errorf("expected frame 0 after g, got %d", um.currentFrame)
	}
}

func TestModelUpdate_NumberJump(t *testing.T) {
	m := New()
	m.Help = NewHelpModel()

	// Jump to 50%
	updated, _ := m.Update(tea.KeyPressMsg{Code: '5', Text: "5"})
	um := updated.(Model)
	expected := (len(frameSet) - 1) * 5 / 10
	if um.currentFrame != expected {
		t.Errorf("expected frame %d for 50%% jump, got %d", expected, um.currentFrame)
	}
}

func TestModelUpdate_Pause(t *testing.T) {
	m := New()
	m.Help = NewHelpModel()
	m.Speed = 15

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	um := updated.(Model)
	if !um.paused {
		t.Error("expected model to be paused after space")
	}
	if cmd != nil {
		t.Fatal("expected pausing playback to stop scheduling ticks")
	}

	updated, cmd = um.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	um = updated.(Model)
	if um.paused {
		t.Error("expected model to be unpaused after second space")
	}
	if cmd == nil {
		t.Fatal("expected unpausing playback to schedule the next tick")
	}
}

func TestModelUpdate_WindowTooSmall(t *testing.T) {
	m := New()
	m.Help = NewHelpModel()

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 50, Height: 10})
	um := updated.(Model)
	if !um.tooSmall {
		t.Error("expected tooSmall to be true for small window")
	}
	if !um.paused {
		t.Error("expected paused to be true for small window")
	}

	view := um.View()
	if !strings.Contains(view.Content, "too small") {
		t.Error("expected 'too small' message in view")
	}
}

func TestModelUpdate_WindowResizeRecoversFromTooSmall(t *testing.T) {
	m := NewDefaultModel()
	m.paused = true
	m.tooSmall = true

	updated, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	um := updated.(Model)
	if um.tooSmall {
		t.Fatal("expected resize to clear tooSmall state")
	}
	if um.paused {
		t.Fatal("expected resize to resume playback")
	}
	if cmd == nil {
		t.Fatal("expected resize recovery to schedule the next tick")
	}
}

func TestModelView(t *testing.T) {
	m := New()
	m.Help = NewHelpModel()

	view := m.View()
	if len(view.Content) == 0 {
		t.Error("View returned empty string")
	}
}

func TestProgressPercent(t *testing.T) {
	tests := []struct {
		name         string
		currentFrame int
		frameCount   int
		want         float64
	}{
		{name: "empty defaults to complete", currentFrame: 0, frameCount: 0, want: 1},
		{name: "single frame is complete", currentFrame: 0, frameCount: 1, want: 1},
		{name: "first frame is zero", currentFrame: 0, frameCount: 10, want: 0},
		{name: "middle frame scales against last frame", currentFrame: 4, frameCount: 9, want: 0.5},
		{name: "last frame is complete", currentFrame: 8, frameCount: 9, want: 1},
		{name: "clamps negative frame", currentFrame: -1, frameCount: 9, want: 0},
		{name: "clamps past end", currentFrame: 99, frameCount: 9, want: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := progressPercent(test.currentFrame, test.frameCount); got != test.want {
				t.Fatalf("progressPercent(%d, %d) = %v, want %v", test.currentFrame, test.frameCount, got, test.want)
			}
		})
	}
}

func TestModelUpdate_AdvancesFrameOnTick(t *testing.T) {
	model := NewDefaultModel()
	model.Speed = 15

	updated, cmd := model.Update(TickMsg{})
	updatedModel := updated.(Model)
	if updatedModel.currentFrame != 1 {
		t.Fatalf("expected tick to advance to frame 1, got %d", updatedModel.currentFrame)
	}
	if updatedModel.Progress.percent != progressPercent(1, len(frameSet)) {
		t.Fatalf("expected progress percent to track frame advance, got %v", updatedModel.Progress.percent)
	}
	if cmd == nil {
		t.Fatal("expected tick to schedule the next frame")
	}
}

func TestModelUpdate_SetsCompleteProgressOnLastFrame(t *testing.T) {
	model := NewDefaultModel()
	model.currentFrame = len(frameSet) - 1
	model.paused = true

	updated, _ := model.Update(TickMsg{})
	updatedModel := updated.(Model)
	if updatedModel.Progress.percent != 1 {
		t.Fatalf("expected complete progress on last frame, got %v", updatedModel.Progress.percent)
	}
}

func TestModelUpdate_PausesAtLastFrameAfterTick(t *testing.T) {
	model := NewDefaultModel()
	model.currentFrame = len(frameSet) - 1
	model.paused = false

	updated, cmd := model.Update(TickMsg{})
	updatedModel := updated.(Model)
	if !updatedModel.paused {
		t.Fatal("expected final tick to pause playback")
	}
	if cmd != nil {
		t.Fatal("expected final tick to stop scheduling more frames")
	}
}

func TestParseFramesRepeatable(t *testing.T) {
	original := asciiString
	defer func() { asciiString = original }()
	first := parseFrames()
	second := parseFrames()
	if !reflect.DeepEqual(first, second) {
		t.Error("repeated parsing changed animation frames")
	}
	if asciiString != original {
		t.Error("parsing mutated the embedded animation source")
	}
}

func TestModelUpdate_SpaceCannotResumeUndersizedWindow(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{
		{Width: minWindowWidth - 1, Height: minWindowHeight},
		{Width: minWindowWidth, Height: minWindowHeight - 1},
	} {
		model := NewDefaultModel()
		updated, _ := model.Update(size)
		model = updated.(Model)
		frame := model.currentFrame
		for press := 0; press < 3; press++ {
			updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeySpace})
			model = updated.(Model)
			if !model.paused || !model.tooSmall || cmd != nil {
				t.Fatalf("space resumed undersized playback: paused=%v, tooSmall=%v, command=%v", model.paused, model.tooSmall, cmd != nil)
			}
			updated, cmd = model.Update(TickMsg{})
			model = updated.(Model)
			if model.currentFrame != frame || cmd != nil {
				t.Fatal("pending tick advanced undersized playback")
			}
		}
		updated, cmd := model.Update(tea.WindowSizeMsg{Width: minWindowWidth, Height: minWindowHeight})
		model = updated.(Model)
		if model.paused || model.tooSmall || cmd == nil {
			t.Fatal("valid resize did not resume playback")
		}
		updated, _ = model.Update(TickMsg{})
		if updated.(Model).currentFrame != frame+1 {
			t.Fatal("playback did not advance after resize")
		}
	}
}
