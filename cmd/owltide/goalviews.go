package main

import (
	"github.com/FuYue-WanJie/owltide/core/goalplan"
	"github.com/FuYue-WanJie/owltide/internal/serve"
)

// wireGoalPlanViews is shared by standalone serve and the live API.
// Both consume precisely the views used by the goals CLI command.
func wireGoalPlanViews(state *serve.State, manager *goalplan.Manager) {
	state.GoalDocs = func() []goalplan.GoalView {
		views, err := manager.GoalViews()
		if err != nil {
			return []goalplan.GoalView{}
		}
		return views
	}
	state.PlanDocs = func() []goalplan.PlanView {
		views, err := manager.PlanViews()
		if err != nil {
			return []goalplan.PlanView{}
		}
		return views
	}
}
