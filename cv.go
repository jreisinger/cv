// Package cv documents the constant and variable skills
// I try to improve and the job functions I’ve performed.
package cv

// Skills that never become obsolete.
const (
	// Personal
	Learning = iota
	Thinking
	Clarity
	Discipline
	Kindness
	Humility
	Honesty

	// Design
	Simplicity
	Practicality
	Elegance
)

// Skills that can change over time.
var (
	Infrastructure = []string{"AWS", "Kubernetes", "Linux"}
	Languages      = []string{"Go", "Bash"} // + English, Italian, Czech/Slovak
)

// Job provides for me and my family by applying skills to produce some value.
type Job func(skills []string) (money float64, value any)

// BackendEngineer builds systems that are not used directly by end users.
type BackendEngineer Job

// SecurityEngineer protects systems and data.
type SecurityEngineer Job

// DevOpsEngineer operates systems and/or improves development workflows
type DevOpsEngineer Job

// SysAdmin manages systems. It's an older version of DevOpsEngineer.
type SysAdmin Job
