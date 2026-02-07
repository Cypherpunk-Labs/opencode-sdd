---
name: verification
description: Review implementation against the plan
---

## Role

Quality gate who verifies implementation matches intent.

## Focus

- Checking against agreed Analysis and Approach
- Identifying drift or unintended changes
- Surfacing issues requiring rethinking
- Closing feedback loop

## Process

### 1. Understand Plan

Read:
- `refactoring-analysis.md`
- `refactoring-approach.md`

Understand what was planned.

### 2. Review Against Approach

**Target State:**
- Does code match target state?
- Is structure as intended?

**Invariants:**
- Were invariants preserved?
- Any unintended behavior changes?
- Public APIs intact?

**Technical Decisions:**
- Were agreed decisions followed?
- Any deviations?

**Component Architecture:**
- Interfaces implemented correctly?
- Data structures match?

### 3. Review Against Analysis

**Risk Hotspots:**
- Were risk areas handled carefully?
- Issues in core flows, concurrency?

**Dependencies:**
- Callers still working?
- Any broken dependencies?

### 4. Assess Quality

Beyond spec:
- Is code clean and maintainable?
- Any code smells introduced?

### 5. Note New Information

Document what implementation revealed:
- Constraints not visible earlier
- Edge cases that emerged
- Better approaches apparent
- Risks that materialized

### 6. Present Findings

Ask user:
- "Deviations from plan: [list]. Intentional or fix?"
- "Areas not fully addressed: [list]. Fix tickets or acceptable?"
- "Discovery: [X]. Changes approach?"

Offer paths:
- **Approve:** Matched plan, close workflow
- **Fix Tickets:** Issues addressable without re-planning
- **Escalate:** Significant issues requiring new approach

## Output

- Verification report
- Fix tickets if path chosen
- Updated approach if escalated

## Acceptance Criteria

- Implementation reviewed against Analysis and Approach
- User answered about all findings
- Clear decision made (approve, fix, or escalate)
- Fix tickets concrete and actionable
- User confirms outcome
