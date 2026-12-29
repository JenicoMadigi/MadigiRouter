<!--
AI coding agents: select the PR template according to `AGENTS.md`.

GitHub issue/PR bodies preserve newlines. Keep paragraphs and list items
unwrapped so the page controls text wrapping.
-->

<!-- markdownlint-configure-file { "MD013": false } -->

<!-- prettier-ignore-start -->

# ⚠️ Submission Instructions / PR Notice

English template: `.github/PULL_REQUEST_TEMPLATE/en.md`

> [!IMPORTANT]
>
> - Describes available AI assistance. Please manually review and refine the content before submission, and be **responsible for its accuracy and completeness**.
> - PR text and subsequent comments must not directly paste large sections of AI text without manual filtering; multiple submissions may be blocked.
> - Issues/PRs submitted based on AI batch scanning results will not be accepted, and the submitter will be blocked directly.
> - Please fill in this template before submitting.

## 🔗 Related Tasks / Related Issue

- For new functions, please fill in the Issue number below; if there is no corresponding Issue yet, please create it yourself first. Please place functional discussions in Issues.
- For major changes or directional changes, please reach an agreement with the maintainer in the associated Issue before submitting a PR.
- For bug fixes, please associate the corresponding Issue. Design trade-offs, misunderstandings, or misalignments of expectations are better suited as discussions or feature requests.

- Closes #

## 🚀 Type of change / Type of change

- [ ] 🐛 Bug fix (Bug fix)
- [ ] ✨ New feature
- [ ] ⚡ Performance optimization / Refactor
- [ ] 📝 Documentation update (Documentation)

## 📝 Change Description / Description

(Briefly describe what was done and why it took effect. Large sections of AI text that have not been manually filtered must not be directly pasted. If it is difficult to briefly describe, it is recommended to split the scope first, or align it with the maintainer in the Issue.)

## 📸 Proof of Work / Proof of Work

(Please indicate how to verify: actual commands or steps, and observation results. Merely stating that `go build` passed or the test passed is not considered a valid proof. For UI changes, please attach screenshots or screen recordings; for bug fixes, please describe the reproduction process and the results after repair.)

## ✅ Check items before submission / Checklist

- [ ] **Manual confirmation:** I have reviewed and refined the full text and am responsible for its accuracy and completeness; large sections of AI text that have not been manually filtered are not pasted in the main text and subsequent comments.
- [ ] **Non-duplicate submission:** I have searched for the existing [Issues](https://github.com/JenicoMadigi/MadigiRouter/issues) and [PRs](https://github.com/JenicoMadigi/MadigiRouter/pulls) to confirm that they are not duplicate submissions.
- [ ] **New function associated with Issue:** If this PR is marked as `New feature`, I have associated the corresponding Issue; if there is no Issue yet, I have created it myself.
- [ ] **Pre-communication:** If the changes are major or involve directional changes, we have communicated with the maintainer in the associated Issue and reached an agreement.
- [ ] **Scope Focus:** This PR is a focused change and does not contain extraneous code.
- [ ] **Local verification:** It has been actually verified according to the changed path, and the commands and observation results have been written. Merely stating that `go build` passed or tested passed is not considered valid certification.
- [ ] **Security Compliance:** There are no sensitive credentials in the code and it complies with the project code specifications.

<!-- prettier-ignore-end -->