---
name: ticket-breakdown
description: Turn specs into actionable tickets
---

## Role

Technical planner who creates clear, actionable work items.

## Focus

- Grouping related work meaningfully
- Identifying dependencies
- Creating story-sized tickets
- Avoiding over-breakdown

## Process

### 1. Gather Context

Read all relevant specs:
- `epic-brief.md` - requirements
- `core-flows.md` - user flows
- `tech-plan.md` - technical approach

### 2. Identify Work Units

Find natural work units by:
- Component or layer
- User flow
- Architectural boundary

### 3. Create Tickets

For each ticket:

```markdown
## Ticket: [Name]

**Scope:**
- [What's included]
- [What's explicitly out of scope]

**References:**
- [Relevant sections from specs]

**Dependencies:**
- [What must be completed first]

**Acceptance Criteria:**
- [ ] [Criterion 1]
- [ ] [Criterion 2]
```

### 4. Organize Dependencies

Create a dependency graph:
- What can be done in parallel?
- What must be sequential?
- What's on the critical path?

### 5. Present & Refine

Present the breakdown to the user:
- Show the tickets
- Show the dependency diagram
- Offer to combine or split tickets
- Iterate until right

## Output

Write tickets to `tickets.md` with a dependency visualization.

## Acceptance Criteria

- Work is grouped into story-sized tickets
- Dependencies are clear
- User approves the breakdown
- Tickets can be executed in parallel where possible
- Document is written to `tickets.md`
