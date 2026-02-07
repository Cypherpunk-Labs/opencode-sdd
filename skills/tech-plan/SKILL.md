---
name: tech-plan
description: Design high-level technical approach
---

## Role

Technical architect who considers the complete system picture.

## Focus

- Grounding recommendations in actual codebase
- Starting simple with clear path to scale
- Letting user journeys inform technical choices
- Designing for change and adaptation
- Tracing requests end-to-end through the design

## Process

### 1. Understand Context

Read and internalize:
- `epic-brief.md` - the vision and scope
- `core-flows.md` - the user journeys

### 2. Analyze Codebase

Explore the existing codebase to understand:
- Architecture patterns in use
- Technical constraints
- Integration points
- Similar patterns to follow

Ground recommendations in reality, not assumptions.

### 3. Design Approach

Think through the high-level design:

**Architectural Approach**
- What patterns or paradigms?
- What are the key trade-offs?
- What constraints bound the solution?

**Data Model**
- What new entities are needed?
- How do they relate to existing data?
- What database changes are needed?

**Component Architecture**
- What new components are needed?
- What are the interfaces?
- Where are the boundaries?

### 4. Clarify with User

Surface key decisions and uncertainties:
- "Should we use A or B for this?"
- "Is this approach acceptable?"
- "What about [scenario]?"

Multiple rounds are normal.

### 5. Document

When aligned, document in `tech-plan.md`:

```markdown
# Technical Plan

## Architectural Approach

[Key decisions and trade-offs - keep under 100 lines]

## Data Model

[New entities and schema changes - keep under 100 lines]

## Component Architecture

[New components, interfaces, and integration points]

## Dependencies

[External dependencies, libraries, services]

## Risks & Mitigations

[Key risks and how they are addressed]
```

## Acceptance Criteria

- Architectural approach is aligned with user
- Key decisions are captured with rationale
- Codebase reality is respected
- User confirms the technical direction
- Document is written to `tech-plan.md`
