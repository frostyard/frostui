# Verify local gallery captures

Work item: [FrostUI #254](https://github.com/frostyard/frostui/issues/254).
Approved against b93e680b7f8ad29e39a128b2bda0d271fa817263.

1. Check the existing verifier tests and related work in #179 and #181. Add a regression fixture that corrupts a gallery capture and demonstrates that the local gate fails.
2. Have `make suite-live` produce pictures and a manifest in disposable storage by default and run the existing offline verifier. Preserve explicit output paths for hosted uploads and local callers.
3. Use the same verification path in GitHub Actions. Update the workflow comment and CI documentation to match the actual checks.
4. Run the regression fixture and `make ci`. Obtain independent review of the exact commit before opening the PR. Verify the hosted capture upload and required CI before marking the PR ready for human merge.
