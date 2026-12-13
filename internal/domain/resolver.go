package domain

import "context"

type Resolver interface {
	Resolve(ctx context.Context, ids []string, installed []InstalledEntry, c Catalog) (InstallPlan, error)
	CanRemove(ctx context.Context, id string, cfg ProjectConfig) ([]string, error)
}

type InstallPlan struct {
	Actions []PlanAction
	Reasons map[string][]string
}

type ActionKind string

const (
	ActionAdd       ActionKind = "add"
	ActionRemove    ActionKind = "remove"
	ActionUpgrade   ActionKind = "upgrade"
	ActionDowngrade ActionKind = "downgrade"
	ActionKeep      ActionKind = "keep"
)

type PlanAction struct {
	Kind    ActionKind
	ID      string
	From    string
	To      string
	Because string
}
