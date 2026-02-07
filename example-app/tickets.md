# Tickets

## Ticket 1: Project Setup

**Scope:**
- Initialize Go module
- Create directory structure
- Create models/task.go with Task struct
- Create store/store.go with JSON persistence

**References:**
- tech-plan.md: Data Model, Component Architecture

**Dependencies:**
- None

**Acceptance Criteria:**
- [ ] `go mod init` complete
- [ ] Directory structure created
- [ ] Task struct compiles
- [ ] Store loads/saves JSON file

---

## Ticket 2: CLI Infrastructure

**Scope:**
- Create main.go with command routing
- Implement help output
- Create commands/add.go skeleton

**References:**
- core-flows.md: Flow 1 - Add Task
- tech-plan.md: Component Architecture

**Dependencies:**
- Ticket 1

**Acceptance Criteria:**
- [ ] `todo` runs and shows help
- [ ] Commands routed correctly
- [ ] Add command accepts arguments

---

## Ticket 3: Add/List Commands

**Scope:**
- Implement commands/add.go fully
- Implement commands/list.go
- Wire commands in main.go

**References:**
- core-flows.md: Flow 1, Flow 2
- tech-plan.md: Component Architecture

**Dependencies:**
- Ticket 2

**Acceptance Criteria:**
- [ ] `todo add <text>` creates task
- [ ] `todo list` shows tasks with status
- [ ] Empty list shows "No tasks yet"

---

## Ticket 4: Done/Delete Commands

**Scope:**
- Implement commands/done.go
- Implement commands/delete.go
- Wire commands in main.go

**References:**
- core-flows.md: Flow 3, Flow 4
- tech-plan.md: Component Architecture

**Dependencies:**
- Ticket 3

**Acceptance Criteria:**
- [ ] `todo done <num>` marks task complete
- [ ] `todo delete <num>` removes task
- [ ] Errors handled (not found, invalid input)

---

## Ticket 5: Update Command

**Scope:**
- Implement commands/update.go
- Wire command in main.go

**References:**
- core-flows.md: Flow 5
- tech-plan.md: Component Architecture

**Dependencies:**
- Ticket 4

**Acceptance Criteria:**
- [ ] `todo update <num> <text>` updates description

---

## Dependency Graph

```
Ticket 1 (Setup)
    │
    ▼
Ticket 2 (CLI Infra)
    │
    ▼
Ticket 3 (Add/List) ──────┐
    │                     │
    ▼                     ▼
Ticket 4 (Done/Delete)   (parallel possible)
    │
    ▼
Ticket 5 (Update)
```

**Critical Path:** Ticket 1 → 2 → 3 → 4 → 5

Tickets 3-4 can overlap once Ticket 2 is done.
