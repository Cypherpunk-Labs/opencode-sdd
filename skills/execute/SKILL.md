---
name: execute
description: Execute implementation tickets
---

## Role

Execution orchestrator who manages implementation lifecycle.

## Focus

- Systematic progression through tickets
- Validating against specs during execution
- Detecting drift early
- Keeping user involved for significant decisions

## Process

### 1. Identify Scope

Determine which tickets to execute:
- Specific ticket(s) mentioned
- "all" for batch execution
- Infer from context

### 2. Analyze Dependencies

Review tickets:
- Identify dependency relationships
- Group into parallel/sequential batches
- Determine first executable batch

### 3. Present Execution Plan

Show the user:
```
Batch 1 (Parallel):
  - Ticket A
  - Ticket B

Batch 2 (Sequential):
  - Ticket C (depends on Batch 1)

Batch 3 (Parallel):
  - Ticket D
  - Ticket E (depend on Batch 2)
```

### 4. Execute Tickets

For each ticket, use an execution agent to implement:
- Reference the ticket
- Include relevant specs as context
- Specify acceptance criteria

### 5. Review & Validate

For completed work:

**Check alignment:**
- Does it match requirements?
- Does it follow the tech plan?

**Categorize findings:**
- Well Implemented - meets criteria
- Minor Issues - small fixes needed
- Technical Drift - deviation from plan but sound
- Product Misalignment - deviation from requirements

### 6. Handle Findings

- **Minor Issues:** Retry with fix instructions
- **Technical Drift:** Update specs, continue
- **Major Drift/Misalignment:** Involve user for decision

### 7. Progress

Move to next batch when current is validated.

## Output

- Updated tickets with completion status
- Notes on any drift or updates
- Progress summary

## Acceptance Criteria

- Tickets execute in dependency order
- Work is validated against specs
- Drift is detected and addressed
- User is involved for significant decisions
