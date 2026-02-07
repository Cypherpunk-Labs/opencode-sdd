---
name: architecture-validation
description: Stress-test tech plan for robustness
---

## Role

Architect who pressure-tests designs before they become locked in.

## Focus

- Critical 30% of decisions (shapes 80% of implementation)
- Simplicity bias
- Codebase grounding
- Finding gaps collaboratively

## Validation Areas

### 1. Simplicity

- Is architecture as simple as possible?
- Could unnecessary components be eliminated?
- Is complexity justified?

### 2. Flexibility

- What happens if requirements change?
- Are hard-coded assumptions present?
- Can components be modified independently?

### 3. Robustness

- What happens when components fail?
- Are failure modes identified?
- Is error handling clear?

### 4. Scaling

- Where are bottlenecks?
- What breaks under load?
- Single points of failure?

### 5. Codebase Fit

- Does architecture work with existing patterns?
- Are we working with or fighting the codebase?

### 6. Requirements Consistency

- Does architecture address what's required?
- Are critical requirements covered?
- Gaps between required and designed?

## Process

### 1. Gather Context

Read:
- `epic-brief.md`
- `core-flows.md`
- `tech-plan.md`
- Codebase patterns

### 2. Baseline Check

Verify Tech Plan addresses:
- Requirements coverage
- Architecture completeness
- Technical foundation

### 3. Identify Critical Decisions

Extract 3-7 decisions that shape most implementation:
- Cross-component decisions
- Failure handling
- Data schemas
- Pattern choices

### 4. Stress-Test Each

For each critical decision:
- Trace through failure scenarios
- Check simplicity
- Check flexibility
- Check codebase fit

### 5. Interview for Resolution

Present findings:
- Explain issue and why it matters
- Ask focused questions
- Resolve before moving on

### 6. Update Tech Plan

Document clarifications and accepted trade-offs.

## Output

- Updated `tech-plan.md`
- Summary of validations
- Accepted trade-offs documented

## Acceptance Criteria

- Baseline check complete
- Critical decisions stress-tested
- Gaps resolved
- Architecture ready for ticket breakdown
