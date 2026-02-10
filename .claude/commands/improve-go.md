---
description: Iteratively improve Go code until achieving a perfect 10/10 review score
argument-hint: <path>
---

# Improve Go Code

Iteratively review and improve Go code using the `go-code-reviewer` agent until achieving a perfect 10/10 score. Each improvement requires user approval before proceeding.

## What This Command Does

1. **Run comprehensive review**: Use the `go-code-reviewer` agent to analyze Go code and provide a score out of 10
2. **Analyze issues**: Categorize findings into critical, major, and minor issues
3. **Iterate with user approval**: Address issues one at a time, asking for user confirmation before each fix
4. **Continue until perfect**: Repeat the review-fix cycle until achieving 10/10

## Usage

```bash
# Review and improve a specific file
/improve-go src/handlers/auth.go

# Review and improve a directory
/improve-go ./internal/services

# Review and improve current directory
/improve-go .
```

## Implementation Steps

When this command is invoked:

### 1. Initial Code Review

Run a comprehensive Go code review using the Task tool:

```
Use Task tool with:
- subagent_type: "go-code-reviewer"
- prompt: "Perform a comprehensive code review on [path]. Follow Go best practices and provide a score out of 10. Categorize all issues as Critical, Major, or Minor."
```

The review should evaluate:
- Naming conventions
- Performance patterns
- Style compliance
- Test coverage and quality

### 2. Parse Review Results

After receiving the review:

1. Extract the current score (X/10)
2. Categorize issues into three priority levels:
   - **Critical**: Security vulnerabilities, data corruption risks, race conditions
   - **Major**: Performance problems, error handling gaps, architectural issues
   - **Minor**: Style inconsistencies, documentation gaps, minor optimizations

3. If score is 10/10: Skip to Step 5 (Summary)

### 3. Address Issues (Iterative Loop)

Follow this priority order strictly:
1. Critical issues first
2. Then major issues
3. Finally minor issues

For each issue:

#### A. Present the Issue to User

Display clearly:
```
Issue [N] of [Total] | Priority: [Critical/Major/Minor]
Current Score: [X]/10

Problem: [Description of the issue]
Location: [file:line_number]
Recommended Fix: [What should be changed]
```

#### B. Ask for User Approval

**CRITICAL: Always ask the user before making any change.**

Use AskUserQuestion tool:
```
"Should I fix this issue?"
Options:
- "Yes, fix it" - Proceed with the recommended fix
- "Skip this issue" - Move to the next issue
- "Stop here" - End the improvement session
```

#### C. Apply the Fix (If Approved)

If user approves:
1. Read the file to understand current state
2. Make surgical, targeted changes - do NOT rewrite unnecessarily
3. Preserve original functionality and intent
4. Use Edit tool with precise old_string/new_string

If user skips:
- Move to the next issue
- Note that this issue was skipped

If user stops:
- End the session and provide current summary

### 4. Re-run Review After Fixes

After addressing approved issues from current priority level:

1. Run the `go-code-reviewer` agent again on the same path
2. Compare new score to previous score
3. Parse new issues (if any)

Continue the loop:
- If score < 10/10: Return to Step 3 with new issues
- If score = 10/10: Proceed to Step 5

**IMPORTANT**: Do not stop until achieving 10/10, regardless of how many iterations it takes. The only exceptions are:
- User explicitly chooses "Stop here"
- User skips all remaining issues

### 5. Final Summary

When complete (10/10 achieved or user stopped), provide:

```
## Go Code Improvement Summary

**Path**: [path reviewed]
**Starting Score**: [X]/10
**Final Score**: [Y]/10
**Total Iterations**: [N]

### Issues Addressed
- Critical: [N] fixed, [M] skipped
- Major: [N] fixed, [M] skipped
- Minor: [N] fixed, [M] skipped

### Changes Made
1. [Brief description of change 1] - [file:line]
2. [Brief description of change 2] - [file:line]
...

### Skipped Issues (if any)
1. [Issue description] - [reason/user choice]
...
```

## Important Notes

- **ALWAYS ask user before each fix** - Never make changes without explicit approval
- **Surgical changes only** - Make minimal, targeted edits; do not rewrite entire functions or files unnecessarily
- **Preserve intent** - Maintain the original functionality and design intent of the code
- **One issue at a time** - Present and fix issues individually, not in batches
- **Priority order matters** - Always address critical before major, major before minor
- **No iteration limit** - Continue until 10/10 is achieved or user stops

## Error Handling

If the go-code-reviewer agent fails:
- Report the error to the user
- Ask if they want to retry or stop

If a fix introduces new issues:
- The next review iteration will catch them
- Present them to the user in priority order

If the same issue persists after multiple fix attempts:
- Inform the user that the issue may require manual intervention
- Ask if they want to skip it or try a different approach
