# Dead Parrot Law: CI gate sandbox

A small mock website for building and testing a security gate in CI. Nothing in
here is real: the firm, the people and the content are made up.

## Stack

* [Astro](https://astro.build) with the Node adapter (server output)
* [Bun](https://bun.sh) for installing and running

## Run it

With Bun:

```bash
bun install
bun run dev        # http://localhost:4321, live reload
bun run build \\\&\\\& bun run start
```

With Docker (this is what CI should use):

```bash
docker build -t ci-gate-sandbox .
docker run --rm -p 4321:4321 ci-gate-sandbox
```

## Pages
| Path | What it is |
|---|---|
| `/` | Home |
| `/about` | About the firm |
| `/contact` | Contact form, posts to `/api/contact` |
| `/newsletter` | Newsletter signup, posts to `/api/newsletter` |
| `/search` | Site search (runs in the browser) |
| `/login` | Member login, posts to `/api/login` |
| `/portal` | Client portal, needs a login |

## Test account
For testing the client portal, including logged-in scans:

- Email: `test@deadparrot.example`
- Password: `norwegian-blue-2026`

Security headers are set in `src/middleware.ts`.


Running Security Checks Locally



All five security checks can be run locally before opening a pull request. Make sure Docker Desktop is running and all commands are executed from the root of the repository unless otherwise specified.



Prerequisites



Before running the security checks locally, install the following:



Git

Docker Desktop (needs to be running)

Bun

Go

jq (sudo apt install jq on Ubuntu)



If using Windows with WSL2, enable Docker integration for your Ubuntu distribution.



Docker automatically downloads the required security scanner images on the first run. No separate installation of OSV Scanner, Gitleaks, Semgrep, or OWASP ZAP is required.



1\. Dependency Scan (OSV Scanner)

Checks installed dependencies for known vulnerabilities



```bash

docker run --rm -v "$PWD":/src \\

&#x20; ghcr.io/google/osv-scanner:latest \\

&#x20; scan source -L /src/bun.lock

```



2\. Secret Scan (Gitleaks)

Scans Git history for exposed passwords, API keys, tokens, and other secrets.



```bash

docker run --rm -v "$PWD":/repo \\

&#x20; zricethezav/gitleaks:latest git /repo --redact

```



3\. Static Analysis (Semgrep)

Scans source code for insecure coding practices and potential vulnerabilities



```bash

docker run --rm -v "$PWD":/src \\

&#x20; semgrep/semgrep semgrep scan \\

&#x20; --config p/default \\

&#x20; --config p/security-audit \\

&#x20; --error /src

```



\*\*The last two checks require the website to be running locally\*\*



```bash

bun install

bun run dev

```



Keep the application running and open a separate terminal



4\. Security Headers (Headercheck)

Checks whether the website returns the required security headers



```bash

cd headercheck

go test ./...

go build -o headercheck .

./headercheck http://localhost:4321

cd ..

```



5\. Dynamic Scan (OWASP ZAP)

Scans the running website for potential security vulnerabilities



```bash

docker run --rm --network host \\

&#x20; -v "$PWD/security:/zap/wrk:rw" \\

&#x20; ghcr.io/zaproxy/zaproxy:stable \\

&#x20; zap-baseline.py \\

&#x20; -t http://localhost:4321 \\

&#x20; -c zap-rules.tsv -I

```



Accepting a Security Finding



Don't block an entire security check to bypass a single finding. Real vulnerabilities should be fixed whenever possible. If a finding is a false positive or an acceptable temporary risk, it can be added to the corresponding tool's ignore list.



OSV Scanner: Add the vulnerability ID to an OSV configuration file

Gitleaks: Add the finding's fingerprint to `.gitleaksignore`

Semgrep: Add a `nosemgrep` comment specifying the rule ID

Headercheck: Add a narrowly scoped exception to the Go checker

OWASP ZAP: Set the corresponding rule to `IGNORE` in `security/zap-rules.tsv`



Every accepted finding must include:



\- The finding or rule ID.

\- The reason it is being accepted.

\- An expiration or review date.



Example:



```text

Finding: Example vulnerability ID

Reason: Confirmed false positive

Expires: 2027-01-01

```



After adding an exception, rerun the security check to verify that it passes. Commit the exception and its justification so it can be reviewed




