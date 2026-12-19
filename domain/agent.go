package domain

// Role is the job an agent does in one run.
type Role string

const (
	// Auditor judges whether the code meets a rule. It cannot change files.
	Auditor Role = "auditor"
	// Builder changes the code until it meets a rule.
	Builder Role = "builder"
	// Reviewer judges whether everything the builders changed is safe to
	// merge without a person looking at it. It cannot change files.
	Reviewer Role = "reviewer"
)

// Task is one run of one agent.
type Task struct {
	Role Role
	// Instructions is the role's standing instructions.
	Instructions string
	// Prompt is what this run is about.
	Prompt string
	// ReadOnly forbids the agent from changing files or running commands.
	ReadOnly bool
}
