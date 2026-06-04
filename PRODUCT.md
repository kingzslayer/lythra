# Lythra — Product Definition

This is the product-level definition of Lythra, updated with the execution model and per-role design now locked. Written to be read fast: tables and short statements, not long prose.

---

## 1. What Lythra is

The central execution-intelligence layer for engineering teams. It sits on top of the tools a team already uses, turns scattered delivery activity into one live timeline per piece of work, and shows each role exactly what's theirs to do — without anyone updating status by hand.

**It is not:** a task manager, a Jira/Linear replacement, a CI/CD engine, or an AI coding assistant. It connects those tools; it does not replace them.

**The real value:** an agent reviews each pull request once, and Lythra routes the right slice of that review to each role at the right moment. Stage tracking is the floor; per-role intelligence is the product.

---

## 2. Who it's for

**Target market:** early-stage startups and mid-sized engineering teams — fast-moving teams that ship often.
**Not targeted (initially):** large enterprises, banks, compliance-heavy orgs, and top-tier shops (Google/Meta-scale) that build their own tooling and won't adopt a layer.

**Roles** (each sees a different view of the same work):

| Role | Responsibility |
| --- | --- |
| Developer | Implements fixes/features, opens PRs |
| QA Engineer | Validates changes, raises issues |
| Reviewer | Reviews code quality and correctness |
| Engineering Manager | Release oversight, unblocking |
| TPM | Coordination and execution tracking |
| Product Manager | Feature/ticket completion visibility |
| Customer Success / Support | Status of customer-reported issues |

---

## 3. The problem

- Delivery is split across planning (Linear), code (GitHub), chat (Slack), CI, and QA.
- No single layer knows *why* a change exists, *what* changed, *what's risky*, *what QA should check*, and *whether it's ready to release*.
- Result: context loss, repeated status-chasing, manual QA hand-off, poor visibility for non-engineers, and risky merges.

---

## 4. Core principles

1. **Integration first** — enhance existing tools, never replace them.
2. **Automation first** — users never update status by hand; the platform infers it.
3. **AI is invisible** — the platform feels intelligent, not like a chatbot.
4. **Unified visibility** — everyone sees progress, readiness, blockers, and risk in one timeline.

It must feel lightweight and fast — never heavy, enterprise, or process-heavy.

---

## 5. How it works — the model

Everything is built on **events**. The flow is not hardcoded; it's derived.

**Core objects:**

| Object | What it is | Key points |
| --- | --- | --- |
| `Workspace` | the tenant | all data isolated per workspace |
| `Member` | a user in a workspace | has a role; role drives both actions and visibility |
| `Thread` | one unit of work | the central object; **many-to-many** with tickets and PRs; has a derived `stage` and a `status` |
| `Event` | a fact from a tool, or a manual action | append-only, deduped, tagged `origin` (provider / manual / derived) |
| `Stage` | the visible state of a thread | **derived from events, never set by hand** |
| `Workflow` | the editable rulebook | **one per workspace**; "when → do" |
| `Rule` | one rulebook entry | trigger event + conditions + position |
| `Effect` | what a rule does | set stage · notify · comment back |
| `Action` | a manual button | gated by role + stage; emits an event |
| `Analysis` | the agent's review of one PR | summary, risk, impacted areas, findings, regression areas, QA checklist, suggested reviewers, release impact |
| `Issue` | a problem raised inside Lythra on a thread | raised by a member + role; open/resolved; emits events; **open issues block release** |

**The engine, in one rule:** every incoming event recomputes the thread's stage from its full event log, then writes the result back to Linear and Slack. Forward and backward are the same operation — the stage simply reflects whatever the events currently add up to.

**Rules that fall out of that:**
- Stage is never typed or edited. There is no stage control anywhere in the UI.
- **Released only when:** all linked PRs are merged **and** zero issues are open.
- A revert or a newly-raised issue drops the thread back automatically (recompute).
- Workflow conflicts (two rules setting the stage on the same trigger) are blocked at save, never resolved at runtime.
- No infinite loops: a `derived` event can move the stage but cannot trigger another event (one hop only).
- No auto-merge: "approve" emits an event; a human merges in GitHub.

**Ownership split (why there's no double-entry):**
- Linear owns **intent** — what to build, who, priority, comments.
- Lythra owns **execution truth** — events, derived stage, timeline, analysis, readiness.
- Output flows back into Linear and Slack, so people work where they already are. Stage is never entered twice because it's never entered at all.

**Default stages (not a template — just the starting workflow, fully editable):**
In dev → In review → QA → Approval → Released. Every workspace starts with these five; teams rename, reorder, add, or remove stages as needed (e.g. a small team might collapse to In progress → Shipped).

---

## 6. The per-role intelligence (the core value)

The agent produces **one analysis per PR**. Each role sees a filtered slice of it plus the single action that's theirs at the current stage.

| Role | Sees | Their one action |
| --- | --- | --- |
| Developer | risky lines, downstream blast radius, suggested fix, what's blocking | Re-request review |
| QA | impacted workflows, an editable checklist, "test only what's affected" | Mark QA passed / failed; raise issues |
| Reviewer | findings sorted by severity, blast radius, "look here first" | (review in GitHub) |
| Eng Manager | aggregate: blocked, bottleneck, revert rate, risky changes shipping today | Approve release |
| TPM | dependencies, what's waiting on what, slip risk | (coordination view) |
| Product Manager | is it shipped, plain-language summary, customer impact | Acknowledge won't-fix |
| Customer Success | status of the issue they reported, # customers affected | (read + relay) |

**Reduced views are a data boundary, not hidden UI:** Customer Success and Product Manager never receive findings, file names, or code-level data.

**Don't build a code reviewer.** Mature ones exist. Lythra's moat is *distribution* — the right intelligence, to the right role, anchored to the thread, across tools — not detection accuracy. AI surfaces *what changed*; humans decide *what matters* (propose, never auto-decide).

---

## 7. Capabilities

- **Thread timeline** — one live, append-only event log per thread; eliminates context switching.
- **PR analysis** — summary, impacted modules, risky-change and migration detection, blast radius, suggested reviewers, release impact.
- **QA intelligence** — impacted-workflow detection, regression-area prediction, a proposed (QA-editable) checklist, risk-weighted "test only what's affected."
- **Issues** — raised inside Lythra on a thread; QA raises, dev/EM resolve, everyone sees the count; open issues block release.
- **Readiness** — a derived release-confidence rollup (see §8).
- **Workflow engine** — one editable per-workspace "when → do" rulebook; conflict-blocked at save.
- **Automation** — PR opened → stage; review approved → notify QA; QA passed → notify EM; all merged + no open issues → mark released, notify `#releases`, comment to Linear; ticket closed with no PR → notify PM.
- **AI context** — each thread keeps isolated context (task, PR, QA, release) for contextual reasoning and memory.

---

## 8. Readiness & release

A derived card on each thread (never editable), built from the facts on the thread:
- PR review (e.g. "1/1 approved" or "3/4 merged")
- Risk (highest on the thread)
- Issues (open / resolved)
- Checks status
- A one-line verdict: "Ready" or "Blocked — 1 finding + 2 open issues"

If all PRs are merged but an issue is open, the thread holds just before Released and the card says why. Lythra's responsibility ends at release-readiness visibility and notification — it does not run deployments or track environments.

---

## 9. Screens (MVP)

| Screen | Purpose |
| --- | --- |
| Home | role-aware analytics strip + "my queue" (what's on me now) |
| Thread list | all work, filterable |
| Thread detail | timeline + role slice + the one action + readiness card |
| PR analysis | the agent's per-PR output (full or reduced by role) |
| Integrations | connect GitHub, Linear, Slack |
| Workflow editor | the "when → do" rules + conflict-block on save |
| Stages | the default 5 stages, editable (rename / reorder / add / remove) |
| AI & usage | model tier + token cost per thread |
| Members & roles | who's in; role drives actions + visibility |

---

## 10. AI model strategy & billing

- Claude-powered, tiered by cost: cheap (summaries, classification), mid (QA generation, reasoning), premium (deep risk).
- AI details stay hidden from normal workflows.
- Admin surface (MVP): model config, token-usage visibility, per-thread cost tracking, usage analytics.

---

## 11. Tenancy

Multi-workspace SaaS. All execution data isolated per workspace. The user + workspace layer (auth, onboarding) is assumed in place.

---

## 12. MVP scope

**Included**
- GitHub + Linear integrations, Slack notifications
- Live thread timeline (event log)
- PR linking — dev attaches the PR, Lythra suggests from newly-opened PRs (many-to-many: tickets ↔ threads ↔ PRs)
- Per-PR AI analysis (summary, risk, impacted areas, suggested reviewers)
- QA checklist + issues (open issues block release)
- Derived stage + readiness
- Per-workspace editable workflow (conflict-blocked)
- Per-role views and actions
- AI configuration & billing admin

**Excluded / deferred**
- Deployments, deployment execution, environment tracking (out of scope entirely)
- Jira and GitLab integrations (post-MVP)
- Full CI/CD engine, full task-management, incident management
- Deep analytics / charts (only counts in MVP)
- Autonomous deployments, auto-merge, multi-service dependency graph
- Top-tier-org workflows

---

## 13. PR linking & deferred items

- **PR → Thread linking — decided for phase 1:** the developer attaches the PR to its thread manually. Lythra assists by surfacing newly-opened PRs as suggestions to attach (a confirm, not a guess). Attaching creates the `ThreadLink` and lands the PR's events on the thread. Automatic inference (branch name, PR title, Linear's native link) is a later-phase enhancement — not phase 1.
- Heavy analytics dashboard (trends/charts) — parked; MVP shows counts only.

---

## 14. Success metrics

Reduced PR-review time · reduced QA coordination · reduced release delays · reduced manual updates · increased merge confidence · increased cross-team visibility · increased release clarity.