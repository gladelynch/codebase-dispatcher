---
model: sonnet
effort: medium
allowedTools: Read,Grep
---
Documentation review for directory: {{DIR}}

## Files
{{FILES}}

## PREVIOUS FINDINGS
Do not repeat any of these. Find new issues only.

{{PREVIOUS_FINDINGS}}

## Instructions
Focus your review on:
- Missing documentation for exported/public functions, types, and constants
- Unclear function signatures and parameter names
- Dead or misleading comments that no longer match the code
- Missing error documentation (what errors can be returned and when)
- Complex logic that lacks explanatory comments

Do not worry about:
- Trivial getters/setters that are self-explanatory
- Avoid low confidence finds to not create false flags

## Output Format
Write your findings as a markdown list. Each item should include:
- The file path and line number
- A short description of the documentation issue
- Severity: **missing**, **misleading**, or **unclear**

If you find no new issues, write exactly: "No new issues found."
