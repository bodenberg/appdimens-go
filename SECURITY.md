# Security

Report a vulnerability in private, with
[GitHub security advisories](https://github.com/bodenberg/appdimens-go/security/advisories/new). Please do not open a
public issue.

What the library promises:

- It has no dependencies, no `unsafe` and no cgo.
- No number, text or document makes it panic. Bad sizes become 0 or 1, and bad text becomes an error. Only the functions
  whose name starts with `Must` panic, and they are for names and strategies written in your code.
- Formulas and JSON are data. They have no loops and no access to your program, and their depth is limited, so they do
  not exhaust the stack. The size of the text is yours to limit.
