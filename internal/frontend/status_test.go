package frontend

import (
	"testing"

	"koru/internal/doctor"
)

func TestDoctorFindingNextStep(t *testing.T) {
	tests := []struct {
		name  string
		issue doctor.Issue
		want  string
	}{
		{
			name:  "missing derived data",
			issue: doctor.Issue{Code: doctor.CodeMissingDerivedFile, Fixable: true},
			want:  "Run: koru doctor --repair-derived",
		},
		{
			name:  "old fixable blob orphan",
			issue: doctor.Issue{Code: doctor.CodeOrphanBlobFile, Fixable: true},
			want:  "Run: koru doctor --prune-orphans",
		},
		{
			name:  "recent non-fixable orphan",
			issue: doctor.Issue{Code: doctor.CodeOrphanDerivedFile, Fixable: false},
			want:  "",
		},
		{
			name:  "missing original blob",
			issue: doctor.Issue{Code: doctor.CodeMissingBlobFile, Fixable: false},
			want:  "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := doctorFindingNextStep(test.issue); got != test.want {
				t.Fatalf("next step = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDoctorReportNextStepFindsSupportedRepairAfterManualFinding(t *testing.T) {
	issues := []doctor.Issue{
		{Code: doctor.CodeMissingBlobFile, Fixable: false},
		{Code: doctor.CodeOrphanBlobFile, Fixable: true},
	}
	if got := doctorReportNextStep(issues); got != "Run: koru doctor --prune-orphans" {
		t.Fatalf("doctorReportNextStep() = %q", got)
	}

	issues = []doctor.Issue{{Code: doctor.CodeMissingBlobFile, Fixable: false}}
	if got := doctorReportNextStep(issues); got != "No supported auto-repair; review findings manually" {
		t.Fatalf("doctorReportNextStep() = %q", got)
	}
}
