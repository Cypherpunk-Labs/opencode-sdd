# Core Flows

## Flow 1: Add Task

**Trigger:** `todo add <task description>`

**Steps:**

1. User runs command with task text
   - App validates input (non-empty)
   - App appends task to storage
   - App displays confirmation: "Added: [task]"

**Exit:** Return to prompt

---

## Flow 2: List Tasks

**Trigger:** `todo list`

**Steps:**

1. User runs command
   - App reads all tasks from storage
   - App displays numbered list with status `[ ]` or `[x]`
   - Empty state: "No tasks yet"

**Exit:** Return to prompt

---

## Flow 3: Complete Task

**Trigger:** `todo done <task number>`

**Steps:**

1. User runs command with task number
   - App validates task exists
   - App marks task as completed
   - App displays: "Completed: [task]"

**Exit:** Return to prompt

---

## Flow 4: Delete Task

**Trigger:** `todo delete <task number>`

**Steps:**

1. User runs command with task number
   - App validates task exists
   - App removes task from storage
   - App displays: "Deleted: [task]"

**Exit:** Return to prompt

---

## Flow 5: Update Task

**Trigger:** `todo update <task number> <new description>`

**Steps:**

1. User runs command with task number and new text
   - App validates task exists
   - App updates task description
   - App displays: "Updated: [task]"

**Exit:** Return to prompt

---

## Error Handling

- Invalid commands: Print usage help
- Missing arguments: Print error and usage
- Task not found: Print "Task [num] not found"
- Empty task: Print "Task cannot be empty"
