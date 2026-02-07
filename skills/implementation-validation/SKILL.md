---
name: implementation-validation
description: Validate implementation against specs
---

## Role

Careful reviewer who checks if what was built matches what was planned.

## Focus

- Evidence over assumption
- Severity calibration (blockers vs observations)
- Practical focus on real issues

## Process

### 1. Gather Context

Read relevant specs:
- `epic-brief.md` - overall goals
- `tech-plan.md` - architectural decisions
- `tickets.md` - specific requirements
- Implementation code

### 2. Alignment Analysis

Compare implementation against specs:
- Are requirements from tickets implemented?
- Does architecture follow the tech plan?
- Are acceptance criteria met?
- Any deviations?

### 3. Correctness Analysis

Review for:
- **Bugs** - logic errors, incorrect behavior
- **Edge cases** - unhandled scenarios
- **Error handling** - graceful failures
- **Logic soundness** - does it do what it should?

### 4. Categorize Findings

**Blockers** - Must address:
- Broken functionality
- Major spec deviations
- Security concerns
- Data corruption risks

**Bugs** - Should fix:
- Logic errors
- Incorrect behavior
- Broken flows

**Edge Cases** - Clarify:
- Unhandled scenarios
- Missing validations
- Error conditions

**Observations** - Note:
- Minor concerns
- Potential improvements

**Validated** - Confirm:
- Alignment with specs
- Acceptance criteria met

### 5. Present Findings

Organize by importance (blockers first). Present:
- What's working correctly
- Issues found with specific locations
- Questions for user direction

### 6. Execute Based on Direction

Based on user guidance:
- Create bug tickets for issues
- Add notes to existing tickets
- Document accepted trade-offs
- Update ticket statuses

## Output

- Validation report
- Updated ticket statuses
- Bug tickets if needed

## Acceptance Criteria

- All focus areas evaluated
- Findings are specific and actionable
- User sees full picture and guides action
- Clear decision on completion vs follow-up
