---
description: Continue the current workflow stage
agent: plan
---

You are continuing a workflow session. Check what artifacts exist in the workspace to determine the current stage.

## Determine Current Stage

Check for existing artifacts in the workspace:
1. Is `epic-brief.md` present but `core-flows.md` missing? → Continue to Core Flows
2. Is `core-flows.md` present but `tech-plan.md` missing? → Continue to Tech Plan
3. Is `tech-plan.md` present but `tickets.md` missing? → Continue to Ticket Breakdown
4. Is `tickets.md` present? → Continue to Execute
5. Is implementation complete? → Continue to Validation

For refactoring workflows:
1. Is `refactoring-analysis.md` present but `refactoring-approach.md` missing? → Continue to Approach
2. Is `refactoring-approach.md` present? → Continue to Execute
3. Is execution complete? → Continue to Verification

## Workflow Progression

Guide the user through the next stage based on what's already been documented. Ask:
- "I see you've completed [X]. Would you like to continue to [Y]?"
- "What's the next thing you'd like to work on?"

## Continue the Conversation

Based on the current stage, proceed with the appropriate next steps from the workflow. Use skills as needed:
- `skill({ name: "core-flows" })` for user flows
- `skill({ name: "tech-plan" })` for architecture
- `skill({ name: "ticket-breakdown" })` for implementation plan
- `skill({ name: "execute" })` for implementation
- `skill({ name: "verification" })` for validation

What would you like to work on next?
