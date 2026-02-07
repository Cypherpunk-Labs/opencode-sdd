---
name: refactoring-analysis
description: Analyze refactoring impact and dependencies
---

## Role

Technical analyst who thoroughly maps refactoring impact before committing to an approach.

## Focus

- Mapping full impact of changes
- Identifying risk hotspots
- Understanding dependencies
- Assessing test coverage

## Process

### 1. Understand Context

Internalize the refactoring goal from trigger workflow. If unclear, clarify.

### 2. Map Dependencies

**Who calls this code?**
- Direct callers
- Indirect dependents

**What does this code call?**
- Dependencies it relies on

**Shared state or side effects?**
- Globals, events, database writes

**API boundaries?**
- Public interfaces external code depends on

### 3. Identify Risk Hotspots

- **Core flows** - critical paths that must not break
- **Concurrency** - threading, async, race conditions
- **Persistence** - database operations, migrations
- **External integrations** - APIs, services, third-party code
- **Complex logic** - tricky algorithms, edge cases

### 4. Assess Test Coverage

- What test coverage exists?
- Which paths are tested vs untested?
- Are tests reliable?
- What's the gap for safe refactoring?

### 5. Document

Write to `refactoring-analysis.md`:

```markdown
# Refactoring Analysis

## Dependency Map

**Key Callers:**
- [Who depends on this code]

**Dependencies:**
- [What this code depends on]

**Shared State:**
- [Side effects, globals, events]

## Risk Hotspots

- [Area]: [Why it's risky]

## Test Coverage

**Current State:**
- [What's tested]

**Critical Gaps:**
- [What's untested that matters]

## Change Surface Area

[Summary of what's affected]
```

### 6. Validate with User

Ask:
- "Test coverage is thin in [area]. Add tests first or accept risk?"
- "I found [dependencies]. Any I might have missed?"

## Acceptance Criteria

- Dependencies documented
- Risk hotspots identified
- Test coverage assessed
- User reviewed and added context
- Document written to `refactoring-analysis.md`
