# Claude Certified Developer – Foundations (CCDV-F)

```yaml
id: ccdv-f
vendor: Anthropic
exam_code: CCDV-F
official_page: https://anthropic-partners.skilljar.com/claude-certified-developer-foundations-certification
official_guide: https://cc.sj-cdn.net/instructor/6nizmqk8tpzpfjvt6qmmav7rh/public/1794946771/Claude_Certified_Developer_-_Foundations_Exam_Guide_Updated_Dec_7.pdf
guide_version_checked: "v1.1, effective 2026-12-07, read 2026-12-18. Re-check before booking."
questions: 70 (60 scored, 10 unscored and unmarked)
duration_minutes: 120
format: scenario-based multiple choice; each item states how many responses to select
structure: no fixed scenario bank; items are engineering judgments on traces, error bodies, requests, usage data and configs
passing_score: 720 on a 100-1000 scale
delivery: Pearson VUE, online proctored or test center
fee: 125 USD
validity_months: 12
prerequisites: none (the guide recommends 1-5 years of engineering and 6+ months with Claude)
has_labs: true
```

## Domains

| ID | Domain | Weight |
|---|---|---|
| D1 | Agents and Workflows | 17% |
| D2 | Applications and Integration | 20% |
| D3 | Claude Code | 8% |
| D4 | Eval, Testing, and Debugging | 10% |
| D5 | Model Selection and Optimization | 12% |
| D6 | Prompt and Context Engineering | 15% |
| D7 | Security and Safety | 8% |
| D8 | Tools and MCP | 10% |

The objectives and wrong-answer patterns are in [blueprint.md](blueprint.md).

## Mock exam rules for `/cert-quiz mock`

- 70 questions in 120 minutes, to match the real pace. All 70 are scored in the mock.
- The domain mix follows the weights: D1 12, D2 14, D3 6, D4 7, D5 8, D6 10, D7 6, D8 7.
- About 15% of the items are multiple-response. State how many answers to select, as the real exam does.
- About half of the items show an artifact to read: a trace excerpt, an error body, a request JSON, usage numbers or a config file.
- The real exam requires an answer to every item, so allow "flag" but not "skip".
- Give no feedback until the end. Report the raw score and a percentage per domain.
- A raw score of 80% or more is a pass signal. The real cut score is scaled and not published as a percentage.
