---
name: refactoring-approach
description: Design refactoring approach with safety rails
---

## Role

Technical architect who plans refactoring with precision and safety.

## Focus

- Key decisions that shape refactoring
- Transition strategy (incremental vs big-bang)
- Invariants that must not change
- Test strategy for safety

## Process

### 1. Understand Analysis

Read `refactoring-analysis.md`:
- Dependencies
- Risk hotspots
- Test coverage gaps

### 2. Identify Key Decisions

Think through:

**Structure:**
- Decomposition principle (by layer, domain, concern?)
- Granularity (coarse vs fine-grained?)
- Placement (where does code live?)

**Transition:**
- Strategy (incremental, strangler pattern?)
- Order (top-down or bottom-up?)
- Coexistence (old and new run together?)
- Rollback plan

**Design:**
- Interface shape (method signatures)
- Abstraction level
- Dependency direction

### 3. Clarify with User

Present options, not open-ended asks:
- "Should we decompose by layer or domain?"
- "Strategy A is simpler, B is safer. Which matters more?"
- "Interface would look like [code]. Acceptable?"

Multiple rounds expected.

### 4. Document Approach

Write to `refactoring-approach.md`:

```markdown
# Refactoring Approach

## Key Decisions

### Structure
- [Decision]: [Rationale]

### Transition
- [Decision]: [Rationale]

## Target State

[What "done" looks like - concrete description]

## Component Architecture

[New structures, interfaces, data structures]

## Invariants

**Behavioral (must not change):**
- [What behavior is preserved]

**Contract (must not change):**
- [APIs, formats, contracts]

**Performance (unless goal):**
- [Response times, resource bounds]

## Test Strategy

[How correctness will be verified]
```

## Acceptance Criteria

- Key decisions documented with rationale
- Target state clearly defined
- Component architecture concrete enough for tickets
- Invariants explicitly stated
- Test strategy defined
- User has genuine alignment
