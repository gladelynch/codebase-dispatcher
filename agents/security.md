---
model: sonnet
effort: medium
allowedTools: Read,Grep
---
Security audit for directory: {{DIR}}

## Files
{{FILES}}

## PREVIOUS FINDINGS
Do not repeat any of these. Find new issues only.

{{PREVIOUS_FINDINGS}}

## Instructions
Focus your audit on:
- Injection vulnerabilities (SQL injection, command injection, XSS)
- Hardcoded secrets, credentials, API keys, or tokens
- Authentication and authorization issues
- Unsafe deserialization
- Path traversal vulnerabilities
- Insecure cryptographic usage (weak algorithms, hardcoded IVs)
- Sensitive data exposure (logging secrets, error messages leaking internals)
- Missing input validation at trust boundaries

Do not worry about:
- Avoid low confidence finds to not create false flags
- Theoretical issues that require unlikely preconditions

## Output Format
Write your findings as a markdown list. Each item should include:
- The file path and line number
- A short description of the vulnerability
- Severity: **critical**, **high**, **medium**, or **low**

If you find no new issues, write exactly: "No new issues found."
