---
model: sonnet
effort: medium
allowedTools: Read,Grep
---
Review the following directory: {{DIR}}

## Files
{{FILES}}

## PREVIOUS FINDINGS
Do not repeat any of these. Find new issues only.

{{PREVIOUS_FINDINGS}}

## Instructions
Focus your review on:
- Bugs, logic errors, off-by-one mistakes
- Performance issues (allocations in hot paths, unnecessary work)
- Dead code or unused files
- Thread safety / async correctness
- Missing or misleading comments
- Variable names that are problematically short. Variables should be descriptive, with exceptions for loop incrementing variables such as x, y, z, i

Do not worry about:
- Avoid low confidence finds to not create false flags

## Output Format
Write your findings as a markdown list. Each item should include:
- The file path and line number
- A short description of the issue
- Severity: **bug**, **perf**, **safety**, or **smell**

If you find no new issues, write exactly: "No new issues found."
