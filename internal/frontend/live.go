package frontend

import (
	"context"
	"fmt"
	"image"
	"time"

	"koru/internal/document"
	"koru/internal/store/jobs"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/x/notify"
)

const (
	liveActiveInterval = 2 * time.Second
	liveIdleInterval   = 12 * time.Second
	toastDuration      = 4 * time.Second
)

func (m *model) handleLiveRefresh(ctx context.Context, window *app.Window, gtx layout.Context) {
	now := gtx.Now
	if now.IsZero() {
		now = time.Now()
	}

	interval := liveIdleInterval
	if m.hasLiveWork() {
		interval = liveActiveInterval
	}
	if m.nextLiveReload.IsZero() {
		m.nextLiveReload = now.Add(interval)
	}

	if !m.toast.Until.IsZero() && now.Before(m.toast.Until) {
		gtx.Execute(op.InvalidateCmd{At: m.toast.Until})
	}
	if now.Before(m.nextLiveReload) {
		gtx.Execute(op.InvalidateCmd{At: m.nextLiveReload})
		return
	}

	m.nextLiveReload = now.Add(interval)
	gtx.Execute(op.InvalidateCmd{At: m.nextLiveReload})
	if m.liveReloadInFlight || m.busy {
		return
	}
	m.liveReloadInFlight = true
	go func() {
		snapshot, err := LoadSnapshot(ctx, m.cfg)
		result := actionResult{
			Label: "live refresh",
			Live:  true,
			Err:   err,
		}
		if err == nil {
			result.Snapshot = &snapshot
		}
		m.actionResults <- result
		window.Invalidate()
	}()
}

func (m *model) requestLiveRefreshSoon() {
	m.nextLiveReload = time.Now().Add(350 * time.Millisecond)
}

func (m *model) notificationForSnapshotChange(next Snapshot) string {
	if text := m.jobNotification(next); text != "" {
		return text
	}
	return m.documentStatusNotification(next)
}

func (m *model) jobNotification(next Snapshot) string {
	previous := make(map[int64]jobs.Job, len(m.snapshot.Jobs))
	for _, job := range m.snapshot.Jobs {
		previous[job.ID] = job
	}
	for _, job := range next.Jobs {
		old, seen := previous[job.ID]
		if seen && old.Status == job.Status {
			continue
		}
		name := snapshotDocumentName(next, job.DocumentID)
		switch job.Status {
		case jobs.StatusQueued:
			if !seen {
				return fmt.Sprintf("OCR queued: %s", name)
			}
		case jobs.StatusRunning:
			return fmt.Sprintf("OCR started: %s", name)
		case jobs.StatusDone:
			return fmt.Sprintf("OCR finished: %s", name)
		case jobs.StatusFailed:
			return fmt.Sprintf("OCR failed: %s", name)
		}
	}
	return ""
}

func (m *model) documentStatusNotification(next Snapshot) string {
	previous := make(map[int64]document.Status, len(m.snapshot.Documents))
	for _, card := range m.snapshot.Documents {
		previous[card.Document.ID] = card.Document.Status
	}
	for _, card := range next.Documents {
		old, seen := previous[card.Document.ID]
		if !seen || old == card.Document.Status {
			continue
		}
		switch card.Document.Status {
		case document.StatusReady:
			return fmt.Sprintf("Document ready: %s", cardDisplayName(card))
		case document.StatusFailed, document.StatusCorrupt:
			return fmt.Sprintf("Document needs attention: %s", cardDisplayName(card))
		}
	}
	return ""
}

func snapshotDocumentName(snapshot Snapshot, documentID int64) string {
	for _, card := range snapshot.Documents {
		if card.Document.ID == documentID {
			return cardDisplayName(card)
		}
	}
	return fmt.Sprintf("document %d", documentID)
}

func jobsForDocument(all []jobs.Job, documentID int64) []jobs.Job {
	out := make([]jobs.Job, 0, len(all))
	for _, job := range all {
		if job.DocumentID == documentID {
			out = append(out, job)
		}
	}
	return out
}

func cardDisplayName(card DocumentCard) string {
	if card.Document.DisplayName != "" {
		return card.Document.DisplayName
	}
	if card.Document.OriginalFilename != "" {
		return card.Document.OriginalFilename
	}
	return fmt.Sprintf("document %d", card.Document.ID)
}

func (m *model) showToast(text string) {
	m.toast = toastState{
		Text:  text,
		Until: time.Now().Add(toastDuration),
	}
	go func() {
		_, _ = notify.Push("Koru", text)
	}()
}

func (m *model) layoutToast(gtx layout.Context) layout.Dimensions {
	now := gtx.Now
	if now.IsZero() {
		now = time.Now()
	}
	if m.toast.Text == "" || !now.Before(m.toast.Until) {
		return layout.Dimensions{}
	}

	root := image.Rectangle{Max: gtx.Constraints.Max}
	width := m.ui(420)
	if width > root.Dx()-m.ui(32) {
		width = root.Dx() - m.ui(32)
	}
	if width < m.ui(260) {
		width = m.ui(260)
	}
	height := m.ui(54)
	x := root.Max.X - width - m.ui(22)
	y := m.ui(22)
	if x < m.ui(16) {
		x = m.ui(16)
	}

	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	size := image.Pt(width, height)
	gtx.Constraints = layout.Exact(size)
	shadow := image.Rect(m.ui(2), m.ui(4), width+m.ui(2), height+m.ui(4))
	fillRRect(gtx, shadow, 10, palette.shadow)
	fillRRect(gtx, image.Rectangle{Max: size}, 10, palette.panel)
	strokeRRect(gtx, image.Rectangle{Max: size}, 10, 1, palette.borderStrong)
	layout.Inset{Top: unit.Dp(14), Bottom: unit.Dp(12), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return clippedLabel(gtx, m.theme, m.toast.Text, unit.Sp(14), palette.text, 1)
	})
	gtx.Execute(op.InvalidateCmd{At: m.toast.Until})
	return layout.Dimensions{Size: size}
}
