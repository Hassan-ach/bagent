package domain

import "context"

// Resolver turns a set of desired resource IDs into a deterministic action
// plan, including transitive dependencies and version checks.
type Resolver interface {
	Resolve(ctx context.Context, ids []string, installed []InstalledEntry, c Catalog) (InstallPlan, error)
	CanRemove(ctx context.Context, id string, cfg ProjectConfig) ([]string, error)
}

// InstallPlan is an ordered set of actions plus the reason for each action.
type InstallPlan struct {
	Actions []PlanAction
	Reasons map[string][]string
}

// ActionKind is the operation a plan action performs.
type ActionKind string

const (
	ActionAdd       ActionKind = "add"
	ActionRemove    ActionKind = "remove"
	ActionUpgrade   ActionKind = "upgrade"
	ActionDowngrade ActionKind = "downgrade"
	ActionKeep      ActionKind = "keep"
)

// PlanAction is one step of an install plan.
type PlanAction struct {
	Kind    ActionKind
	ID      string
	From    string
	To      string
	Because string
}
