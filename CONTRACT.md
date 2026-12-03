# Native Clingo integration contract (v0.1)

- GE-GO-01: Business rules and data are external ASP program strings; no domain-specific logic is compiled into the wrapper.
- GE-GO-02: The native adapter links the maintained Clingo 5.x C library directly using CGO. No subprocess, Python runtime or custom solver.
- GE-GO-03: Solve returns shown symbols and satisfiable, unsatisfiable or unknown status; an interrupted solve is not unsatisfiable.
- GE-GO-04: Every solve owns its control and handle; close the handle before freeing control. Copy symbols before advancing or closing the handle. No C pointer escapes the adapter.
- GE-GO-05: A positive model cap limits returned models; exhaustion is reported separately. Zero model cap is not allowed in this initial interface.
- GE-GO-06: Reject empty input, embedded NUL, invalid model cap and already-cancelled requests before native calls.
- GE-GO-07: Cancellation during solving uses asynchronous solve + wait + cancel; grounding is synchronous and not guaranteed interruptible.
- GE-GO-08: A build without the clingo tag fails explicitly when asked to solve. Never simulate a native result.
- GE-GO-09: Two unrelated external ASP domains must pass the same native solver integration path.
- GE-GO-10: Only trusted ASP is accepted in this local prototype; no remote untrusted input, no claims of hard memory limits, uniform sampling or multi-shot reuse.

## Acceptance tests
Input validation and no-native build tests run without system dependencies. Native tagged tests verify satisfiability, unsatisfiability, model cap, external domain independence, concurrent calls and invalid ASP rejection. Docker builds run both suites.
