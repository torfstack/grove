package tray

import (
	"fmt"
	"strings"
	"time"

	"github.com/torfstack/grove/internal/daemon"
)

func Reduce(previous Memory, sample Sample, service ServiceState, opts Options) (Memory, View) {
	m := previous
	if m.profile != opts.ProfileDir {
		m = Memory{profile: opts.ProfileDir}
	}
	report := sample.Status
	fresh := sample.Err == nil && report.ProfileState == "available" && report.Profile != nil
	if fresh {
		facts := *report.Profile
		m.facts = &facts
	}
	v := View{Status: "Active", IconName: "grove-idle", TooltipTitle: opts.Name}
	owner := "unknown"
	if report.Owner == "active" || report.Owner == "inactive" {
		owner = report.Owner
	}
	lines := []string{"Daemon ownership: " + owner}
	headline := "Running"
	if owner == "inactive" {
		headline = "Daemon stopped"
		v.IconName = "grove-stopped"
	}
	lines, headline = v.recordAttempt(lines, headline, owner, report.LastRecorded, report.Transfer)
	lines, headline = v.recordProfile(lines, headline, report.ProfileState, fresh, m.facts)
	if sample.Err != nil || owner == "unknown" || report.ProfileState == "unavailable" || !fresh && m.facts == nil {
		headline = "Status unavailable"
		v.Status = "NeedsAttention"
		v.IconName = "grove-attention"
		if sample.Err != nil {
			lines = append(lines, "Retained information is historical")
		}
	}
	lines = append([]string{headline}, lines...)
	v.TooltipText = strings.Join(lines, "\n")
	v.Rows = []Row{{ID: 1, Label: opts.Name}, {ID: 2, Label: headline}}
	for i, line := range lines[1:] {
		v.Rows = append(v.Rows, Row{ID: int32(10 + i), Label: line})
	}
	v.addActions(opts, service, report.LastRecorded, owner, sample.Err == nil, fresh)
	return m, v
}

func (v *View) recordAttempt(lines []string, headline, owner string, observed *daemon.Observation, transfer string) ([]string, string) {
	if observed == nil {
		return append(lines, "No completed attempt recorded"), headline
	}
	phase := safePhase(observed.Phase)
	lines = append(lines, "Last recorded phase: "+phase)
	outcome := attemptLabel(observed.Outcome)
	lines = append(lines, outcome)
	if observed.AttemptFinishedAt != nil {
		lines = append(lines, "Last attempt finished: "+observed.AttemptFinishedAt.UTC().Format(time.RFC3339))
	}
	mode := "unknown"
	if observed.Mode == daemon.ModeDownload || observed.Mode == daemon.ModeTwoWay {
		mode = string(observed.Mode)
	}
	lines = append(lines, "Mode: "+mode)
	if owner == "active" && phase == "paused" {
		headline = "Paused"
		v.IconName = "grove-paused"
	}
	if owner == "active" && phase == "syncing" {
		headline = "Syncing (last recorded)"
		switch transfer {
		case "download":
			v.IconName = "grove-downloading"
		case "upload":
			v.IconName = "grove-uploading"
		default:
			v.IconName = "grove-syncing"
		}
	}
	if owner == "active" && phase != "syncing" && observed.Outcome == "failed" {
		headline = "Last sync failed"
		v.IconName = "grove-attention"
		v.Status = "NeedsAttention"
	}
	if observed.RemoteOutcome == "failed" {
		lines = append(lines, "Last remote check failed")
		v.Status = "NeedsAttention"
		v.IconName = "grove-attention"
	}
	return lines, headline
}

func (v *View) recordProfile(lines []string, headline, state string, fresh bool, facts *daemon.ProfileView) ([]string, string) {
	if state == "busy" {
		lines = append(lines, "Profile details busy")
	} else if !fresh {
		lines = append(lines, "Profile details unavailable")
	}
	if facts == nil {
		return lines, headline
	}
	label, recovery := "Conflicts", "Recovery pending"
	if !fresh {
		label, recovery = "Last known conflicts", "Last known recovery pending"
	}
	lines = append(lines, fmt.Sprintf("%s: %d", label, facts.ConflictCount))
	if fresh && len(facts.SkippedFiles) > 0 {
		lines = append(lines, fmt.Sprintf("Files skipped: %d", len(facts.SkippedFiles)))
	}
	if facts.RecoveryPending {
		lines = append(lines, recovery)
	}
	if !facts.PopulationComplete {
		lines = append(lines, "Population incomplete")
	}
	if facts.ConflictCount > 0 || facts.RecoveryPending {
		v.Status = "NeedsAttention"
		v.IconName = "grove-attention"
		headline = "Needs attention"
	}
	return lines, headline
}

func (v *View) addActions(opts Options, service ServiceState, observed *daemon.Observation, owner string, available, fresh bool) {
	if opts.Control != nil && observed != nil && owner == "active" && available {
		paused := observed.Phase == "paused"
		toggle := Row{ID: 112, Label: "Pause sync", Enabled: true, Action: ActionPause}
		if paused {
			toggle = Row{ID: 113, Label: "Resume sync", Enabled: true, Action: ActionResume}
		}
		v.Rows = append(v.Rows, toggle, Row{ID: 114, Label: "Sync now", Enabled: !paused, Action: ActionSync})
	}
	quitLabel := "Quit tray"
	if opts.OpenWindow != nil {
		v.Rows = append(v.Rows, Row{ID: 104, Label: "Open Grove", Enabled: true, Action: ActionOpen})
		quitLabel = "Quit Grove"
	}
	v.Rows = append(v.Rows, Row{ID: 100, Label: "Refresh status", Enabled: true, Action: ActionRefresh})
	if service.Unit != "" {
		state := "Service: " + service.Phase
		if service.Reason != "" {
			state += "; " + service.Reason
		}
		v.Rows = append(v.Rows, Row{ID: 101, Label: state}, Row{ID: 102, Label: "Start " + opts.ServiceInstance + " service", Enabled: service.CanStart && owner == "inactive" && available && fresh, Action: ActionStart}, Row{ID: 103, Label: "Stop " + opts.ServiceInstance + " service", Enabled: service.CanStop, Action: ActionStop})
	}
	v.Rows = append(v.Rows, Row{ID: 110, Separator: true}, Row{ID: 111, Label: quitLabel, Enabled: true, Action: ActionQuit})
}

func safePhase(phase string) string {
	switch phase {
	case "starting", "syncing", "waiting", "paused", "stopping", "stopped":
		return phase
	default:
		return "unknown"
	}
}
func attemptLabel(outcome string) string {
	switch outcome {
	case "completed":
		return "Last sync completed"
	case "failed":
		return "Last sync failed"
	case "busy":
		return "Last sync busy"
	case "cancelled":
		return "Last sync cancelled"
	default:
		return "No completed attempt recorded"
	}
}
