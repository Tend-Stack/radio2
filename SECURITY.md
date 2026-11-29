# Security policy

## What is in scope
- The Go reference library and the `radio2` command line tool, especially the network limits in `discover/` (section 10.2 of the specification: timeouts, size limit, redirects, no downgrade to `http`, refusal of development addresses).
- The in-browser validator on the website (radio2.org).
- Security problems in the specification itself, such as the verification and ownership rules.

Ordinary bugs and wording problems are not security reports. Use the issue forms for those.

## Supported versions
While the version starts with `0.`, only the `main` branch is supported.

## How to report
Use GitHub private vulnerability reporting: open the Security tab of this repository and choose "Report a vulnerability", or go to https://github.com/Tend-Stack/radio2/security/advisories/new.

Please do not open a public issue or pull request for a vulnerability.

## What to expect
We will acknowledge your report within 7 days. After that we will tell you what we plan to do, and credit you in the fix if you want that.
