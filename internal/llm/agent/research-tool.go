package agent

// GORILLA OVERRIDE: parallel-role research, so this program can investigate a
// question instead of guessing at it.
//
// WHY THIS EXISTS
//   On 2026-08-13/14 an assistant spent two days and two multi-hour engine
//   rebuilds trying to make WhatsApp video calling work by patching a video
//   encoder. WhatsApp's calling gate never checks the video encoder; it checks
//   SharedArrayBuffer, which was one environment variable away. The failure was
//   not intelligence. It was working alone: no survey of what already existed
//   on the machine, no check for prior art, and — decisively — nobody read the
//   target's own feature detection. A structured multi-role investigation found
//   the answer in 38 minutes using the same model on the same day.
//
//   The `agent` tool could not express that. It takes a bare prompt: no role,
//   no output contract, no model of its own, and its helpers cannot reach the
//   web at all (TaskAgentTools is glob/grep/ls/view). Research needs all four.
//
// WHAT THIS ADDS OVER `agent`
//   1. ROLES with non-overlapping lanes, so helpers cannot all wander to the
//      same obvious place. Overlap is money spent twice; a gap is a wrong
//      answer. The four mandatory lanes are fixed for that reason.
//   2. AN OUTPUT CONTRACT every helper must satisfy, and which is CHECKED here
//      rather than hoped for. Malformed replies are reported as malformed
//      instead of being silently synthesised into a confident answer.
//   3. EVIDENCE TIERS. Every claim carries how it is known. A claim that
//      entered as one forum comment must not leave as a fact.
//   4. ITS OWN AGENT ENTRY (config.AgentResearch) so helpers can run a cheaper
//      model than the coder, and WEB ACCESS (ResearchAgentTools).
//
// PARALLEL, AND WHY THAT IS NOT A CONTRADICTION
//   The `agent` tool's docs say helpers run one at a time, and that is true of
//   the MODEL: it cannot overlap its own tool calls. It is not true inside a
//   single tool. This is one tool call, so the helpers within it run
//   CONCURRENTLY, capped at ResearchMaxInFlight. Six helpers take about as long
//   as the slowest one rather than the sum of six.
//
//   Sequential was the first implementation and it was simply wrong: helpers
//   wait on a provider, not on this CPU, so serialising them bought nothing and
//   multiplied the wall-clock by the agent count.
//
// COST — read before raising the default
//   Parallel is FASTER, not CHEAPER. N helpers is still N LLM sessions and N
//   times the tokens. That is why the 4..10 clamp exists and why roles should
//   be scaled to the question. Tokens are a recurring bill for the people this
//   is built for.

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/tools"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/lsp"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/permission"
	"github.com/opencode-ai/opencode/internal/session"
)

const (
	ResearchToolName = "research"

	// The owner's bounds. Below 4 the ground is not covered; above 10 the
	// synthesising model skims, and a synthesiser that skims is worse than
	// helpers that never ran.
	ResearchMinAgents     = 4
	ResearchMaxAgents     = 10
	ResearchDefaultAgents = 6

	// How many helpers may be in flight at once.
	//
	// Helpers are network-bound: they wait on a provider, not on this CPU, so
	// running them concurrently costs no extra tokens and turns N sequential
	// round-trips into roughly one. That is the whole reason this tool exists
	// rather than the model calling `agent` N times — the model cannot overlap
	// its own tool calls, but a single tool can overlap what it does inside.
	//
	// GORILLA OVERRIDE 2026-08-14: raised from 4 to 11 at the owner's decision.
	//
	// The old reasoning is preserved because it was not wrong, only outweighed:
	//
	//	"Capped rather than unbounded because providers rate-limit, and ten
	//	 simultaneous streams from one key earns a 429 that looks like a bug.
	//	 Four is enough to hide almost all the latency: the 4 mandatory lanes
	//	 finish in one wave."
	//
	// What that missed is what a cap of 4 does to a run of 10. Six helpers sat
	// invisibly queued — absent from /tasks, absent from the status count, and
	// unkillable, because the registry only knew about helpers that had already
	// taken a slot. A user selected 10, was shown 4, and concluded the feature
	// was broken. He was reading the only evidence available to him.
	//
	// 11 = ResearchMaxAgents + 1, so a full run never queues, plus one spare
	// slot. The 429 risk is real and has not gone away — it is now VISIBLE
	// instead of hidden: a rate-limited helper shows as FAILED with a red
	// marker rather than silently shortening the investigation. A cap that
	// hides failure is worse than a failure you can see.
	//
	// The deciding argument, from the owner: research is MANUALLY TRIGGERED.
	// Nobody is surprised by it, the user is sitting there when it fires and
	// can watch it and kill it, and "there are times when you have to roll the
	// hard six and actually do the research". A throttle that quietly halves an
	// investigation the user deliberately asked for protects the wrong party.
	ResearchMaxInFlight = ResearchMaxAgents + 1
)

type researchTool struct {
	sessions    session.Service
	messages    message.Service
	lspClients  map[string]*lsp.Client
	permissions permission.Service
}

type ResearchParams struct {
	Question string `json:"question"`
	Context  string `json:"context"`
	Agents   int    `json:"agents"`
	Roles    string `json:"roles"`
	Mode     string `json:"mode"`
	// Doctrine selects the discipline: "" / "standard" is the everyday run;
	// "dossier" is the professional product — two-axis grading, a gap round,
	// the assessment format. Gated on the /context dossier row: the schema
	// only offers it when armed, and Run refuses it when not.
	Doctrine string `json:"doctrine"`
	// Plan is the investigation's sub-questions, ranked, written by the model
	// in charge before the helpers start: every helper gets them, and each
	// says which it could not answer. See ResearchMaxPlan.
	Plan []string `json:"plan"`
}

// ResearchMaxPlan bounds the plan. GORILLA OVERRIDE (2026-10-11): the doctrine
// (FM 2-0, ATP 2-22.9) and OSINT-DOCTRINE.md call for 3 to 7 ranked
// sub-questions before collection; the code had no planning stage at all.
// More than seven is a list, not a plan, and every helper pays to read it.
const ResearchMaxPlan = 7

// cleanPlan trims the plan and refuses one that is not a plan. An empty plan
// is allowed: it is optional, and a run without one works as it always has.
func cleanPlan(raw []string) ([]string, string) {
	var plan []string
	for _, q := range raw {
		if q = strings.Join(strings.Fields(q), " "); q != "" {
			plan = append(plan, q)
		}
	}
	if len(plan) > ResearchMaxPlan {
		return nil, fmt.Sprintf("the plan has %d sub-questions; at most %d. Rank them and keep the %d the answer "+
			"depends on most: every helper reads all of them.", len(plan), ResearchMaxPlan, ResearchMaxPlan)
	}
	return plan, ""
}

// researchRole is one investigator's lane. Lane is what it must cover;
// prevents records the failure it exists to stop, and is included in the
// prompt so a weak model understands WHY its lane is narrow.
type researchRole struct {
	ID       string
	Title    string
	Lane     string
	Prevents string
}

// The role library. The first four are MANDATORY and always run, in this
// order. Everything after is added only as the agent budget allows.
var researchRoles = []researchRole{
	{
		ID:    "local",
		Title: "LOCAL — what already exists here",
		Lane: "Search THIS machine and THIS project before anything else. Installed packages, " +
			"existing scripts and tools, project docs, README and CLAUDE.md/AGENTS.md files, memory " +
			"or notes directories, and anything already built that bears on the question. Report what " +
			"exists and its ACTUAL state — distinguish 'built and verified' from 'designed but never " +
			"tested', because that difference usually decides the answer.",
		Prevents: "Building a second copy of something the user already owns. This is the single most expensive failure mode.",
	},
	{
		ID:    "prior_art",
		Title: "PRIOR ART — has someone already solved this",
		Lane: "Find other people's solutions: repositories, packages, forks, distro packages. For each, " +
			"establish whether it ACTUALLY works, from its ISSUE TRACKER rather than its README. A README " +
			"states an intention; an issue thread states what happened. Name versions.",
		Prevents: "Days spent reinventing a fix that shipped upstream last month.",
	},
	{
		ID:    "primary_source",
		Title: "PRIMARY SOURCE — what do the authoritative documents say",
		Lane: "Go to source code, commits, specifications, release notes, changelogs and official docs. " +
			"Quote them with URLs or file:line. Where a blog post and a commit disagree, the commit wins " +
			"and you say so.",
		Prevents: "Believing a summary over the code that contradicts it.",
	},
	{
		ID:    "requirement",
		Title: "REQUIREMENT — what does the target actually demand",
		Lane: "Read what the TARGET itself checks, not what we assume it checks. Its feature detection, " +
			"its API contract, its error paths, its actual shipped code where you can reach it. State the " +
			"precise conditions it tests and in what order.",
		Prevents: "Fixing something the target never looks at. This is the exact error that cost two days and is why this lane is mandatory.",
	},
	{
		ID:    "verifier",
		Title: "VERIFIER — try to refute the others",
		Lane: "You are given the other helpers' findings. Attack them. Default to NOT ESTABLISHED when " +
			"evidence is thin. Grade every load-bearing claim's evidence tier and flag any resting on a " +
			"single README or forum comment. Say which claims apply to a DIFFERENT version, platform or " +
			"distro than the user's, because those are not available to them.",
		Prevents: "A confident wrong answer surviving to the end. This is the expensive failure, not ignorance.",
	},
	{
		ID:    "cost",
		Title: "COST — what would this actually cost the user",
		Lane: "Price every candidate route in the user's real currency: download size in MB, build time in " +
			"hours on THEIR hardware, RAM and CPU requirements, and whether it needs a paid account or a " +
			"credit card. State download size in both bytes and hours on a slow link where that matters.",
		Prevents: "Recommending something technically correct and practically unavailable.",
	},
	{
		ID:    "history",
		Title: "HISTORY — how did it get this way",
		Lane: "Trace deprecations, removed backends, renamed flags, and abandoned approaches. Establish " +
			"which version changed what, and whether the user's installed version is before or after each " +
			"change. A fix in a version they do not have is not a fix they have.",
		Prevents: "Applying advice written for a version that no longer resembles the one installed.",
	},
	{
		ID:    "sidestep",
		Title: "SIDESTEP — is the whole approach avoidable",
		Lane: "Assume the stated approach is wrong. What entirely different route reaches the same goal? " +
			"Different protocol, different tool, different layer, or an existing product that already does " +
			"it. Judge each on whether it actually reaches the goal, not on elegance.",
		Prevents: "Optimising a route that should have been abandoned.",
	},
	{
		ID:    "adversary",
		Title: "ADVERSARY — what breaks, leaks, or is not permitted",
		Lane: "Security, licensing and failure consequences of each candidate route. What data leaves the " +
			"machine, what licence forbids redistribution, what fails at scale or on the user's specific " +
			"hardware.",
		Prevents: "A route that works in testing and is unusable or unshippable in practice.",
	},
	{
		ID:    "completeness",
		Title: "COMPLETENESS CRITIC — what did nobody look at",
		Lane: "You are given the other helpers' findings. Do not summarise them. Name what was NOT covered: " +
			"a source unread, a claim untested, an obvious route nobody considered, a constraint everyone " +
			"ignored. Then name the single cheapest experiment that would most reduce the remaining " +
			"uncertainty.",
		Prevents: "A thorough-looking investigation with a hole in the middle.",
	},
}

// dossierRoles is the role library a DOSSIER run uses instead of researchRoles.
// Same structure and the same rule: the first four are mandatory and always
// run, in this order; the rest are added as the agent budget allows.
//
// GORILLA FIX (2026-10-05): audit finding O1. /osint promised a professional
// assessment of ANY question and ran the software-engineering lanes above for
// every one of them, because selectRoles read one table whatever the doctrine.
// A dossier on a health or money question therefore paid a full model session
// for LOCAL ("search THIS machine and THIS project, installed packages"),
// another for PRIOR ART (repositories and issue trackers) and another for
// REQUIREMENT ("its feature detection, its API contract"). At four helpers
// every lane was the wrong shape and one of them was reading the user's disk
// on behalf of a question about the world.
//
// These lanes are cut by KIND OF SOURCE, which is what "all-source" means: the
// record, the literature, the reporting, and the case against. No lane here
// may search the user's own machine, and dossier helpers are not handed the
// tools to do it (see dossierHelperTools) — an instruction alone would be one
// more unverified promise.
//
// The peeking lanes sit at positions 5 and 10, the same positions the
// standard table has them, so a supervised dossier audits the same number of
// lanes as a supervised research run of the same size. That is a convenience,
// not an invariant: every forecast asks RunShapeFor with the doctrine.
//
// Role ids contain no hyphen, here or above. Helper session ids are
// "<call id>-<role id>" and recovery splits on that; see splitHelperID.
var dossierRoles = []researchRole{
	{
		ID:    "official",
		Title: "OFFICIAL RECORD — what the primary and official sources say",
		Lane: "Go to the bodies that hold the record itself: legislation and regulations, court and " +
			"regulator filings, government and intergovernmental statistics, standards, registries, and " +
			"the named organisation's own published documents. Quote them with URL and date. Where a " +
			"summary and the record disagree, the record wins and you say so. State the jurisdiction and " +
			"the date each document applies to.",
		Prevents: "A dossier built on what people say a document says, when the document was one fetch away.",
	},
	{
		ID:    "scholarly",
		Title: "SCHOLARLY AND DATA — what the research literature and the datasets show",
		Lane: "Search the peer-reviewed literature and the open datasets: systematic reviews before single " +
			"studies, the dataset before the article quoting it. For each result state the study type, " +
			"the sample or coverage, the year, and whether it is peer reviewed or a preprint. Report " +
			"figures and ranges as the source gives them; do not round a hedge into a certainty.",
		Prevents: "One striking study standing in for a literature that does not agree with it.",
	},
	{
		ID:    "reporting",
		Title: "REPORTING — news and contemporaneous accounts",
		Lane: "Find what was reported at the time and since: news coverage, press statements, situation " +
			"reports, dated first-hand accounts. Build the dated sequence of who reported what, and when. " +
			"For each item name the outlet, the date, and whether it did its own reporting or is " +
			"repeating a wire, a press release or another outlet.",
		Prevents: "Treating the most recent or most repeated account as the best one.",
	},
	{
		ID:    "dissent",
		Title: "COUNTER-EVIDENCE — the strongest case against the obvious answer",
		Lane: "Assume the answer the other lanes are likely to reach is wrong. Search for the evidence, " +
			"the credible critics and the data that contradict it: retractions, corrections, failed " +
			"replications, minority reports, official denials, and the affected party's own account. " +
			"Report the strongest opposing case at full strength, graded on its own evidence, and say " +
			"plainly if an honest search found none.",
		Prevents: "A confident assessment that never met the evidence against it.",
	},
	{
		ID:    "provenance",
		Title: "PROVENANCE — where each claim originally came from",
		Lane: "You are given the other helpers' findings. For every load-bearing claim, trace it to its " +
			"ULTIMATE ORIGIN: the first observer, document or dataset. Say which claims that look " +
			"independently confirmed in fact descend from one origin (circular reporting), which sources " +
			"have an interest in the answer, and which claims you could not trace at all. Lower the " +
			"credibility digit of any claim whose confirmations are not independent, and say that you did.",
		Prevents: "Ten outlets repeating one press release being counted as ten confirmations.",
	},
	{
		ID:    "chronology",
		Title: "CHRONOLOGY — what changed, and when",
		Lane: "Establish the dated sequence that bears on the question: when each rule, figure, policy or " +
			"state of affairs began, changed or ended, and which version is in force now. Report every " +
			"fact with the date it was true. Where two sources disagree, check first whether they simply " +
			"describe different dates.",
		Prevents: "An answer that was correct for a situation that no longer exists.",
	},
	{
		ID:    "interests",
		Title: "INTERESTS — who is speaking, and what they gain",
		Lane: "Identify the parties with a stake in the answer: who funds, owns, regulates, sells or " +
			"campaigns. For each, find what they have said on the record and what they gain or lose by " +
			"it, from sources other than themselves where possible. A source with an interest is not " +
			"thereby wrong; it is graded with the interest stated.",
		Prevents: "An advocate's account being read as a neutral one because nobody asked who was paying.",
	},
	{
		ID:    "baseline",
		Title: "BASELINE — how often, how much, compared with what",
		Lane: "Find the base rates and comparators that give the question its scale: how common, how " +
			"large, how this case compares with the same measure elsewhere or at another time. Take the " +
			"figures from statistical offices and datasets, with the year and the definition used. A " +
			"number with no denominator is reported as such.",
		Prevents: "A figure that sounds alarming or reassuring only because nothing was put beside it.",
	},
	{
		ID:    "practical",
		Title: "PRACTICAL — what a person acting on this would run into",
		Lane: "Find what the sources say about acting on each candidate answer: cost, eligibility, " +
			"waiting times, legal limits, known risks, and how these differ by country or jurisdiction. " +
			"Take it from the bodies that administer the thing and from documented experience, not from " +
			"your own judgement of what is sensible.",
		Prevents: "An assessment that is correct and of no use to the person who asked.",
	},
	{
		ID:    "completeness",
		Title: "COMPLETENESS CRITIC — what did nobody look at",
		Lane: "You are given the other helpers' findings. Do not summarise them. Name what was NOT covered: " +
			"a kind of source unread, a claim untested, an obvious explanation nobody considered, a " +
			"party nobody heard from. Then name the single cheapest search that would most reduce the " +
			"remaining uncertainty.",
		Prevents: "A thorough-looking investigation with a hole in the middle.",
	},
}

// DoctrineDossier is the doctrine string of a dossier run. The empty string is
// the everyday run.
const DoctrineDossier = "dossier"

// roleLibrary returns the role table a run of this doctrine draws from.
func roleLibrary(doctrine string) []researchRole {
	if doctrine == DoctrineDossier {
		return dossierRoles
	}
	return researchRoles
}

// knownRoleIDs is every role id either table defines, without duplicates.
func knownRoleIDs() []string {
	seen := map[string]bool{}
	var ids []string
	for _, lib := range [][]researchRole{researchRoles, dossierRoles} {
		for _, r := range lib {
			if !seen[r.ID] {
				seen[r.ID] = true
				ids = append(ids, r.ID)
			}
		}
	}
	return ids
}

func roleIDs(lib []researchRole) []string {
	ids := make([]string, len(lib))
	for i, r := range lib {
		ids[i] = r.ID
	}
	return ids
}

// DossierLaneTitles is the lane headings of a dossier run of n helpers, in the
// order they run. The /osint page prints these rather than typing a list that
// would describe some other program by the next release.
func DossierLaneTitles(n int) []string {
	roles, _ := selectRolesFor(DoctrineDossier, "", n)
	titles := make([]string, len(roles))
	for i, r := range roles {
		titles[i] = r.Title
	}
	return titles
}

// Roles that must be given the other helpers' findings to do their job.
func rolePeeksAtOthers(id string) bool {
	return id == "verifier" || id == "completeness" || id == "provenance"
}

// SupervisedSessions reports what a supervised run of n helpers ACTUALLY costs,
// in sessions, and how many lanes really get audited.
//
// GORILLA FIX 2026-08-14: the /research dialog computed this as n*2, and the
// tool's own report header as len(roles)*2. Both are wrong for every helper
// count except 4, because supervision iterates firstWave ONLY — the peeking
// roles (verifier, completeness) read the other lanes' work and are never
// themselves audited.
//
// Measured against the real selectRoles: 4→8, 5→9, 6→11, 7→13, 8→15, 9→17,
// 10→18, against a printed 8,10,12,14,16,18,20. At 10 helpers the user was
// billed for two whole sessions that never run, and told 10 of 10 lanes were
// checked when 8 were.
//
// Both numbers are returned together on purpose: the session count and the
// audited-lane count are the same fact, and quoting one without the other is
// how "DOUBLE / every lane checked twice" got printed over a run that does
// neither.
func SupervisedSessions(n int) (sessions, audited int) {
	return SupervisedSessionsFor("", n)
}

// SupervisedSessionsFor is SupervisedSessions for a named doctrine, so the
// /osint gate counts the dossier's lanes rather than the standard ones.
func SupervisedSessionsFor(doctrine string, n int) (sessions, audited int) {
	roles, _ := selectRolesFor(doctrine, "", n)
	audited = auditableLanes(roles)
	return len(roles) + audited, audited
}

// auditableLanes counts the lanes a supervised run will actually audit: the
// blind ones. This is the same partition the scheduler uses for firstWave, kept
// in one function so the forecast and the run cannot disagree.
func auditableLanes(roles []researchRole) int {
	n := 0
	for _, r := range roles {
		if !rolePeeksAtOthers(r.ID) {
			n++
		}
	}
	return n
}

// RunShape forecasts a run: how many model sessions it creates, how many lanes
// get audited, how many sequential BATCHES it takes, and roughly how long it
// lasts in seconds.
//
// GORILLA FIX 2026-08-14: the /research screen printed a per-minute rate and a
// run total with no DURATION between them, so the one quantity that carries the
// difference between parallel and supervised was invisible. The screen said
// "DOUBLE" next to two identical rates and the user — correctly — read that as
// broken arithmetic. Supervised does not burn faster; it burns for twice as
// long. Without the duration on screen that is unverifiable, and an
// unverifiable number on this screen is worth nothing.
//
// Batches, not helpers, set the wall clock: at most ResearchMaxInFlight run at
// once, so 10 blind lanes are 3 batches, not 1. The peeking lanes (verifier,
// completeness) are a further batch because they must read the others' output
// first, and under supervision the auditors are a whole extra pass over the
// blind lanes.
//
// The batch COUNT is exact. The seconds come from secondsPerBatch: measured on
// this machine once enough helpers have been timed, assumed until then, and the
// screen says which.
func RunShape(mode string, n int) (sessions, audited, batches int, seconds float64) {
	return RunShapeFor("", mode, n)
}

// secondsPerBatch is how long one batch of helpers takes: about as long as one
// helper, because a batch runs concurrently.
//
// GORILLA FIX (2026-10-05): audit finding S3. RunShape multiplied batches by
// ResearchStepsPerHelper x ResearchSecondsPerStep, the invented 15 seconds,
// and never looked at config.MeasuredSecondsPerHelper. So the /research screen
// printed "THIS RUN ... 45s of running" and a per-minute rate derived from it,
// and a few lines lower "MEASURED: Ns per helper" from this machine's own runs,
// and the two did not agree. The measured median is the duration of a helper,
// which is the duration of a batch, so it is used directly when it exists.
func secondsPerBatch() (seconds float64, measured bool) {
	if secs, _, ok := config.MeasuredSecondsPerHelper(); ok && secs > 0 {
		return secs, true
	}
	return float64(config.ResearchStepsPerHelper) * config.ResearchSecondsPerStep, false
}

// RunShapeFor is RunShape for a named doctrine.
func RunShapeFor(doctrine, mode string, n int) (sessions, audited, batches int, seconds float64) {
	roles, _ := selectRolesFor(doctrine, "", n)
	audited = auditableLanes(roles)
	peeking := len(roles) - audited

	width := ResearchMaxInFlight
	if mode == ModeSequential {
		width = 1
	}
	ceilDiv := func(a, b int) int {
		if a <= 0 {
			return 0
		}
		return (a + b - 1) / b
	}

	batches = ceilDiv(audited, width)
	sessions = len(roles)
	if mode == ModeSupervised {
		batches += ceilDiv(audited, width) // the auditors, a second full pass
		sessions += audited
	}
	batches += ceilDiv(peeking, width)

	perBatch, _ := secondsPerBatch()
	seconds = float64(batches) * perBatch
	return sessions, audited, batches, seconds
}

// PeakInFlight is how many helpers can be running at one moment for a run of
// this many sessions in this mode. Both cost gates ask here.
//
// GORILLA FIX (2026-10-05): audit findings S6 and O7. The /research screen typed
// `inFlight := 4`, the cap this file abandoned on 2026-08-14, while the /osint
// gate used min(sessions, ResearchMaxInFlight). Two screens priced one engine
// two ways. Neither was the scheduler's figure: the widest wave is the blind
// lanes, since the auditors and the peeking lanes only start after them.
func PeakInFlight(doctrine, mode string, helpers int) int {
	if mode == ModeSequential {
		return 1
	}
	roles, _ := selectRolesFor(doctrine, "", helpers)
	blind := auditableLanes(roles)
	widest := max(blind, len(roles)-blind)
	return max(1, min(widest, ResearchMaxInFlight))
}

// Execution modes. Sequential is concurrency of 1, so all three share one
// scheduler rather than three code paths that can drift apart.
const (
	ModeSequential = "sequential"
	ModeParallel   = "parallel"
	ModeSupervised = "supervised"
)

// supervisorPrompt asks one checker to audit one lane's report BEFORE the
// orchestrator ever sees it as a finding.
//
// The verifier ROLE and this SUPERVISION LAYER are different things and both
// earn their place: the verifier reads everything and attacks the conclusion;
// a supervisor reads exactly one lane and audits whether that lane's own
// evidence supports its own claims. A weak claim can survive the verifier by
// never being the conclusion it chose to attack.
func supervisorPrompt(role researchRole, question, report string) string {
	return fmt.Sprintf(`SUPERVISOR AUDIT of one researcher's report. You are not
researching. You are deciding whether their work can be trusted.

THE QUESTION UNDER INVESTIGATION:
%s

THE LANE THIS RESEARCHER WAS GIVEN:
%s
%s

THEIR REPORT:
%s

Audit it. For each claim ask: does the evidence cited ACTUALLY support it, is the
tier honest, and did they stay in their lane? A claim tiered primary_source that
cites a forum post is mis-tiered and that is the failure you exist to catch.

You may use your tools to spot-check a claim, but do NOT redo their research.

OUTPUT — use exactly these headings:

## VERDICT
One word: APPROVED | WEAK | REJECTED
  APPROVED - claims are supported and tiers are honest
  WEAK     - usable, but specific claims are over-stated or under-evidenced
  REJECTED - the findings cannot be relied on

## PROBLEMS
One bullet per problem, quoting the claim. Write "none" if there are none.
Say plainly if a claim is mis-tiered, unsupported, out of lane, or contradicted.

## SAFE TO USE
The subset of their findings you would stand behind, restated compactly. If the
verdict is REJECTED, write "nothing from this lane".`,
		strings.TrimSpace(question), role.Title, role.Lane, strings.TrimSpace(report))
}

// sourceAtlas is the curated slice of the 985-source registry
// (docs/source-registry.json) that rides in every helper prompt: the
// strongest FREE, reachable source per research domain, anchor names first.
//
// GORILLA OVERRIDE (2026-08-17): ATP 2-22.9 requires every research plan to
// contain "identification of information sources and HOW those sources will
// be accessed" — until now helpers had working tools but no map, which is how
// a lane ends up googling for what the World Bank serves as a keyless API.
// ~950 tokens per helper, per run (not per turn); the owner chose reach over
// minimalism for research runs, which are manually triggered and budgeted.
// Regenerate from the registry when it changes; TestSourceAtlas guards shape.
//
// GORILLA FIX (2026-10-05): audit findings S11 and O4. The atlas told every
// helper "the full 985-source registry ships in docs/". It does not ship: only
// this file is embedded, and an installed copy is one executable with no docs
// folder beside it. A helper was being pointed at a file that is not there.
// The user-facing texts made the matching claim from the other side ("hundreds
// of real sources", "a 985-source registry"). What a helper is actually given
// is the entries below, and SourceAtlasCount is how anything that wants to
// state a number gets it.
//
//go:embed source-atlas.txt
var sourceAtlas string

// atlasEntry matches one source line of the atlas: two spaces of indent, a
// name, then its "[grade reach]" tag. Continuation lines are indented further
// and section headings are not indented at all.
var atlasEntry = regexp.MustCompile(`(?m)^  \S.*?\[[A-F] ([^\]]+)\]`)

// SourceAtlasCount reports how many sources ride in every helper prompt, and
// how many of those need a free registration key before they answer.
func SourceAtlasCount() (total, needKey int) {
	for _, m := range atlasEntry.FindAllStringSubmatch(sourceAtlas, -1) {
		total++
		if strings.Contains(m[1], "API-key") {
			needKey++
		}
	}
	return total, needKey
}

// researchMethod is the collection cycle every helper works, injected into
// every helper prompt.
//
// GORILLA OVERRIDE (2026-08-17): ported from the owner's OSINT doctrine (the
// intelligence cycle: direction -> collection -> vetting -> analysis ->
// dissemination), fused with the two durable pieces of Anthropic's published
// research prompts (claude-cookbooks patterns/agents/prompts): the
// start-wide-then-narrow search strategy and an explicit stop condition.
// Measured need, 2026-08-07: with working tools, models searched one keyword
// ("deception"), never tried the synonym ("lie"), and padded results with
// invented DOIs. Method failures, not capability failures — so the method is
// imposed here. The audit of Anthropic's own prompts (2026-08-17) found the
// same hole from the other side: vet: 0, credib: 0 occurrences — their
// collector carries no vetting instructions at all.
//
// GORILLA FIX (2026-10-05): two typed facts removed. The keyless source list
// was six names here and "seven" in the tool description (audit finding S13);
// web_search actually serves more than either, so the list is now read from
// tools.KeylessSearchSources. And a dossier helper was told to "check this
// machine before the web" (audit finding O1), on a question about the world.
func researchMethod(steps int, doctrine string) string {
	local := `   - find: THIS machine — code, docs, configs, installed tools. Check here
     before the web; the answer already being on disk is common.`
	if doctrine == DoctrineDossier {
		local = `   - THIS MACHINE IS OUT OF BOUNDS. The question is about the world, not
     about this computer. You have no tool that reads or searches local
     files, and you must not ask for one.`
	}
	return fmt.Sprintf(`METHOD — work this cycle, in order:

1. DIRECTION. From your lane, write down the two to four specific questions you
   must answer. Every tool call serves one of them.
2. COLLECTION. Your tools and what each is for:
%s
   - web_search: these sources work with no key:
     %s.
     source web is the open web; the tool
     says if it is missing. Start with one or two BROAD
     queries to map the ground, then narrow. Short queries beat long ones.
   - web_fetch: read a page you already have the address of.
   If a term returns nothing, try its synonyms and neighbouring terms before
   concluding absence — an index that misses one word often holds its twin.
3. VETTING. Before a result enters FINDINGS, establish: who wrote it, when, and
   which version or platform it applies to. A claim about a version the user
   does not run is labelled as such or left out. A source that merely repeats
   another source adds nothing to a claim's tier.
4. STOP CONDITION. The user is shown a cost estimate assuming
   about %d tool calls from you. When two consecutive calls add nothing new,
   stop and write up — searching past that point is spend, not diligence.
   Absence after an honest search is a reportable finding.
`, local, strings.Join(tools.KeylessSearchSources(), " / "), steps)
}

const researchOutputContract = `
OUTPUT — use EXACTLY these five headings, in this order, and nothing else at the
top level. Your reply is parsed. A missing heading is reported as malformed.

## ANSWER
Two to five sentences answering YOUR LANE directly. No preamble.

Then this line, ALWAYS, as the last line of the section:
BASIS: <the single strongest EVIDENCE below that this answer rests on> | TIER: <tier>

If the answer rests on nothing you actually looked at, say exactly that:
BASIS: nothing consulted, this is the model's prior knowledge | TIER: unsourced

An answer with no basis line is malformed. This is not bureaucracy: an answer
is the one sentence anybody reads, and an unsourced one is indistinguishable
from a checked one once it is written down.

## FINDINGS
One bullet per finding, each in this exact shape:
- CLAIM: <one sentence> | EVIDENCE: <URL, commit, file:line, version, or command output> | QUOTE: "<the exact words in that source that say it, copied, at most 30 words>" | TIER: <tier>

CODE CHECKS THESE LINES before anyone reads your answer. A URL in EVIDENCE that
you did not open with web_fetch in this lane is flagged as cited-not-opened; a
QUOTE that is not in the page you fetched is flagged as quote-not-found. Either
marks the claim UNSUPPORTED. A search result's snippet is not the page: fetch
it, or do not cite it. When the evidence is not a page (a file, a command's
output), write QUOTE: none.

TIER must be one of, strongest first:
  primary_source    a commit, spec, source file, release note, or official doc
  config            a distro build file, package spec, or actual setting on disk
  multiple_reports  several independent reports naming a version
  single_claim      one README or one forum post. Weak. Label it honestly.
  unsourced         nothing was consulted; this is the model's prior knowledge.
                    THE WEAKEST. It may be perfectly true and it is still not
                    evidence, because nobody can check it and the model cannot
                    tell you where it came from.

## SOURCES TRIED
One line per source or query consulted, INCLUDING the ones that returned
nothing — "web_search scholar 'X': nothing relevant" is a finding about
coverage. Every EVIDENCE entry above must trace to a line here; an
investigation that lists only its hits cannot be audited.

## CONFIDENCE
Exactly one word: proven | strong | plausible | speculative

## NOT ESTABLISHED
What you could not determine, stated plainly. This section is not optional and
"nothing" is rarely the honest answer.

RULES
- Never present a single_claim as fact.
- Never cite a source you did not open. A DOI or URL you constructed from
  memory is an invention, not evidence — leave the claim in NOT ESTABLISHED
  instead.
- A well-supported NO is a complete answer. If nobody has ever done this, say so
  plainly rather than digging to avoid reporting failure.
- Do not repeat another helper's claim to make it look stronger. A claim's tier
  never improves by being restated.
- Stay in your lane. Another helper is covering the ground you are tempted by.
- You cannot modify anything. Investigate and report.
`

func (r *researchTool) Info() tools.ToolInfo {
	return r.infoWithDoctrine(r.infoBase())
}

// infoBase is the schema WITHOUT the dossier addition.
//
// GORILLA FIX (2026-08-17): calibration measures this, not Info(). Measuring
// Info() while the dossier row was armed counted the dossier's tokens twice —
// once inside tool.research (which had grown by them) and once as the
// tool.dossier row — inflating the /context header total by ~163. Same
// double-count class as the research basis figure fixed on 2026-08-14: two
// rows must measure disjoint things or the total is fiction.
//
// GORILLA FIX (2026-10-05): audit findings S4 and S13. The text told the model
// that supervised "audits each lane" and "roughly doubles" the cost, which the
// comment on SupervisedSessions had already recorded as false above four
// helpers, and that web_search has "seven keyless scholarly sources" where the
// method text listed six. The session counts and the source count below are
// now computed from the scheduler and from web_search's own list.
func (r *researchTool) infoBase() tools.ToolInfo {
	minSup, _ := SupervisedSessions(ResearchMinAgents)
	maxSup, maxAudited := SupervisedSessions(ResearchMaxAgents)
	supervisedCost := fmt.Sprintf("%d helpers become %d sessions, %d become %d (%d of the %d lanes audited)",
		ResearchMinAgents, minSup, ResearchMaxAgents, maxSup, maxAudited, ResearchMaxAgents)
	info := tools.ToolInfo{
		Name: ResearchToolName,
		Description: "Investigate a question with several helper agents in fixed, non-overlapping roles, " +
			"then report their findings for you to synthesise.\n\n" +
			"USE THIS WHEN the answer is not already known and being wrong is expensive: 'is this approach " +
			"even right', 'has someone solved this', 'why does X not work', 'what should we build'. " +
			"Do NOT use it for something a single grep, file read or command answers — that is pure waste.\n\n" +
			"HOW IT WORKS. Four mandatory lanes always run: LOCAL (what already exists here), PRIOR ART " +
			"(has someone solved it), PRIMARY SOURCE (what the authoritative documents say) and REQUIREMENT " +
			"(what the target actually demands). Extra agents add VERIFIER (tries to refute the others), " +
			"COST, HISTORY, SIDESTEP, ADVERSARY and COMPLETENESS CRITIC. Helpers can search the web, fetch " +
			"pages, and read the filesystem; they cannot modify anything.\n\n" +
			"MODES. 'parallel' (default) runs helpers concurrently — 6 helpers take about as long as the " +
			"slowest one. 'sequential' runs them one at a time. 'supervised' adds a second agent that audits " +
			"each BLIND lane before you see it and returns APPROVED/WEAK/REJECTED. The lanes that read the " +
			"others' work (VERIFIER, COMPLETENESS CRITIC) are not audited.\n\n" +
			"SCALE THE RUN TO THE QUESTION before choosing agents: a single factual question with one likely " +
			"answer = 4 (the mandatory lanes); a comparison or 'which approach' question = 5-6, adding verifier " +
			"and cost; an open-ended investigation or one where being wrong is expensive = 7+ and consider " +
			"mode=supervised. Over-spawning is the main way this tool wastes the user's money.\n\n" +
			"Helpers carry the find tool (local search: ranked, with context lines) and web_search " +
			fmt.Sprintf("(%d sources that need no key, plus the open web when this machine has a route to it), and follow a ",
				len(tools.KeylessSearchSources())) +
			"collection method: direction, broad-then-narrow collection, source vetting, an explicit stop " +
			"condition, and a SOURCES TRIED log including queries that returned nothing.\n\n" +
			"COST. Parallel is faster, NOT cheaper: 6 helpers is still 6 LLM sessions and 6x the tokens, and " +
			"'supervised' adds one more session per audited lane: " + supervisedCost + ". Ask for 4 unless the question genuinely spans more " +
			"ground. Helpers use the 'research' agent model from config, which you can point at a cheaper " +
			"model than the coder.\n\n" +
			"YOU are the orchestrator. This tool returns each helper's findings with their evidence tiers; " +
			"reading them, resolving disagreements and writing the answer is your job. Do not repeat a " +
			"single_claim to the user as fact.",
		Parameters: map[string]any{
			"question": map[string]any{
				"type": "string",
				"description": "The research question, stated fully. Helpers cannot see the conversation, " +
					"so include everything needed to understand it.",
			},
			"context": map[string]any{
				"type": "string",
				"description": "Facts ALREADY established, pasted into every helper so none of them pays to " +
					"re-derive what you know. Include the environment (OS, hardware, versions), constraints " +
					"that disqualify options, and anything already proven or ruled out. Strongly recommended: " +
					"omitting it is the main way a research run wastes money.",
			},
			"agents": map[string]any{
				"type": "integer",
				"description": fmt.Sprintf("How many helpers, %d to %d (default %d). %d runs the mandatory "+
					"lanes only. Each one is a full LLM session (run together in parallel mode, one after another in "+
					"sequential mode) — scale to the question, not to the maximum.",
					ResearchMinAgents, ResearchMaxAgents, ResearchDefaultAgents, ResearchMinAgents),
			},
			"mode": map[string]any{
				"type": "string",
				"enum": []string{"sequential", "parallel", "supervised"},
				"description": "How helpers run. 'parallel' (default) runs them concurrently, so the wall-clock " +
					"is the slowest helper rather than the sum — same token cost, much less waiting. " +
					"'sequential' runs one at a time: slower, but easier to follow and gentler on a " +
					"rate-limited key. 'supervised' is parallel PLUS a second agent auditing each blind lane's " +
					"report before you see it, returning APPROVED / WEAK / REJECTED with the problems named — " +
					"up to DOUBLE the sessions and the tokens (" + supervisedCost + "), for when being wrong is expensive.",
			},
			"plan": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
				"description": fmt.Sprintf("Optional, recommended: the %d-%d sub-questions the answer depends on, most important "+
					"first, each answerable by one sourced statement. Every helper gets them; more than %d is refused.",
					3, ResearchMaxPlan, ResearchMaxPlan),
			},
			"roles": map[string]any{
				"type": "string",
				"description": "Optional comma-separated role IDs to run instead of the default set: " +
					strings.Join(roleIDs(researchRoles), ", ") +
					fmt.Sprintf(". The count still clamps to the %d..%d bounds.", ResearchMinAgents, ResearchMaxAgents),
			},
		},
		Required: []string{"question"},
	}
	return info
}

// info wraps the static schema with the dossier addition when — and only
// when — the /context row is armed. The everyday loadout never pays for it.
func (r *researchTool) infoWithDoctrine(base tools.ToolInfo) tools.ToolInfo {
	if !config.LoadoutEnabled(config.DossierComponentID) {
		return base
	}
	return addDoctrine(base)
}

// addDoctrine applies the marginal schema unconditionally. Split out so the
// cost can be measured without consulting — or disturbing — the loadout.
func addDoctrine(base tools.ToolInfo) tools.ToolInfo {
	base.Description += dossierSchemaBlurb()
	base.Parameters["doctrine"] = dossierParamSchema()
	return base
}

// selectRoles picks the roles of a standard run. Explicit IDs win; otherwise
// the library order is taken, which puts the four mandatory lanes first by
// construction.
func selectRoles(spec string, want int) ([]researchRole, string) {
	return selectRolesFor("", spec, want)
}

// selectRolesFor picks the roles to run from the doctrine's own library.
//
// GORILLA FIX (2026-10-05): audit finding O1. There was one library, so a
// dossier ran the software-engineering lanes. An id from the OTHER library is
// refused by name rather than honoured: honouring "local" on a dossier run is
// the exact fault being fixed, and it must not come back through the `roles`
// parameter.
func selectRolesFor(doctrine, spec string, want int) ([]researchRole, string) {
	library := roleLibrary(doctrine)
	byID := make(map[string]researchRole, len(library))
	for _, role := range library {
		byID[role.ID] = role
	}

	var notes []string
	var explicit []researchRole
	seen := make(map[string]bool)
	for _, raw := range strings.Split(spec, ",") {
		id := strings.ToLower(strings.TrimSpace(raw))
		if id == "" || seen[id] {
			continue
		}
		role, ok := byID[id]
		if !ok {
			notes = append(notes, fmt.Sprintf("unknown role %q ignored (this run's roles are: %s)",
				id, strings.Join(roleIDs(library), ", ")))
			continue
		}
		seen[id] = true
		explicit = append(explicit, role)
	}
	if len(explicit) == 0 {
		chosen := append([]researchRole(nil), library...)
		if len(chosen) > want {
			chosen = chosen[:want]
		}
		return chosen, strings.Join(notes, "; ")
	}

	// GORILLA FIX (2026-10-11): the mandatory lanes are placed FIRST and are
	// never cut. This topped the explicit roles up from the library and then
	// truncated to `want`, so roles="cost" at four helpers ran cost, local,
	// prior_art and primary_source: the requirement lane, which checks the
	// answer against what was actually asked, was silently gone. The test that
	// covered it counted lanes and never asked which.
	mandatory := library
	if len(mandatory) > ResearchMinAgents {
		mandatory = mandatory[:ResearchMinAgents]
	}
	chosen := append([]researchRole(nil), mandatory...)
	inChosen := make(map[string]bool, len(library))
	for _, role := range chosen {
		inChosen[role.ID] = true
	}
	var dropped []string
	for _, role := range explicit {
		switch {
		case inChosen[role.ID]:
		case len(chosen) < want:
			chosen = append(chosen, role)
			inChosen[role.ID] = true
		default:
			dropped = append(dropped, role.ID)
		}
	}
	if len(dropped) > 0 {
		notes = append(notes, fmt.Sprintf("%s not run: the %d mandatory lanes and the roles before it fill the %d helpers of this run (ask for more helpers to add it)",
			strings.Join(dropped, ", "), len(mandatory), want))
	}
	for _, role := range library {
		if len(chosen) >= want {
			break
		}
		if !inChosen[role.ID] {
			inChosen[role.ID] = true
			chosen = append(chosen, role)
			notes = append(notes, fmt.Sprintf("added %s to fill the %d helpers", role.ID, want))
		}
	}
	return chosen, strings.Join(notes, "; ")
}

// laneOutcome is one helper's result in a run.
type laneOutcome struct {
	reply string
	err   error
	spend helperSpend
}

// peerDigest is what the second-wave (peeking) lanes read: every blind lane's
// report and, on a supervised run, that lane's audit beneath it.
//
// GORILLA FIX (2026-10-11): the audits were computed before the second wave
// "so the verifier reads audited work", and then never given to it. The
// verifier re-checked claims a supervisor had already rejected, and missed
// the ones it had flagged WEAK.
func peerDigest(roles []researchRole, results []laneOutcome, audits []string, wave []int) string {
	var peers strings.Builder
	for _, i := range wave {
		if results[i].err != nil {
			continue
		}
		fmt.Fprintf(&peers, "### %s\n%s\n\n", roles[i].Title, strings.TrimSpace(results[i].reply))
		if i < len(audits) {
			if a := strings.TrimSpace(audits[i]); a != "" {
				fmt.Fprintf(&peers, "#### Supervisor's audit of this lane\n%s\n\n", a)
			}
		}
	}
	return peers.String()
}

// buildPrompt assembles one helper's instructions. Everything the helper knows
// is here: it cannot see the conversation or the other helpers.
func buildPrompt(role researchRole, question, sharedContext, peerFindings string, index, total int, doctrine string, plan ...string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "You are helper %d of %d in a research investigation. Your role is:\n\n%s\n\n",
		index+1, total, role.Title)
	fmt.Fprintf(&b, "YOUR LANE — cover this and only this:\n%s\n\n", role.Lane)
	fmt.Fprintf(&b, "WHY YOUR LANE IS NARROW: %s\n\n", role.Prevents)
	fmt.Fprintf(&b, "THE QUESTION UNDER INVESTIGATION:\n%s\n\n", question)

	if len(plan) > 0 {
		b.WriteString("THE PLAN — the sub-questions this investigation must answer, most important first. Answer the ones " +
			"your lane can reach; in NOT ESTABLISHED, name by number each one your lane could not:\n")
		for i, q := range plan {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, q)
		}
		b.WriteString("\n")
	}
	if strings.TrimSpace(sharedContext) != "" {
		fmt.Fprintf(&b, "ALREADY ESTABLISHED — treat as given, do NOT re-derive any of this:\n%s\n\n", sharedContext)
	}
	if strings.TrimSpace(peerFindings) != "" {
		fmt.Fprintf(&b, "THE OTHER HELPERS REPORTED THE FOLLOWING. Your job is to test it, not to agree with it:\n%s\n\n", peerFindings)
	}

	b.WriteString(researchMethod(config.ResearchStepsPerHelper, doctrine))
	if doctrine == "dossier" {
		b.WriteString(dossierMethodAddendum)
	}
	b.WriteString("\n")
	b.WriteString(sourceAtlas)
	if doctrine == "dossier" {
		b.WriteString(dossierOutputContract)
	} else {
		b.WriteString(researchOutputContract)
	}
	return b.String()
}

// dossierSchemaBlurb and dossierParamSchema are the marginal schema the model
// sees ONLY while the /context dossier row is armed — the everyday loadout
// does not pay for a feature that is switched off.
//
// GORILLA FIX (2026-10-05): audit findings O1 and O2. This said the doctrine
// "adds a bounded gap round". Nothing added one: the round is a follow-up call
// the model may make, and nothing bounded it either. The bound now exists
// (reserveDossierCall) and the text says what the code does. The dossier lanes
// are named from their own table, because the `roles` parameter above lists
// the standard ids and those are refused on a dossier run.
func dossierSchemaBlurb() string {
	return "\n\nDOSSIER DOCTRINE (armed on this install). Pass doctrine=\"dossier\" ONLY when the user " +
		"chose it through /osint — never volunteer it, the run costs several times an ordinary question. " +
		"It replaces the lanes above with open-source lanes that never touch this machine (role ids: " +
		strings.Join(roleIDs(dossierRoles), ", ") + "), switches helpers to two-axis intelligence " +
		"grading (source reliability A-F x information credibility 1-6), and your synthesis must follow " +
		"the dossier product format the tool's report will spell out. " +
		fmt.Sprintf("You MAY make ONE follow-up dossier call per question to close a load-bearing gap; "+
			"the tool holds it to %d helpers in the first call's mode and refuses any call after it.",
			ResearchMinAgents)
}

func dossierParamSchema() map[string]any {
	return map[string]any{
		"type": "string",
		"enum": []string{"standard", "dossier"},
		"description": "Investigation discipline. \"standard\" (default): the everyday run. \"dossier\": the " +
			"professional product — ONLY when the user explicitly chose it via /osint; it multiplies cost.",
	}
}

// DossierSchemaTokens is the per-turn cost of arming the all-source row.
//
// GORILLA FIX (2026-08-17): measured by DIFFERENCE between the two real
// schemas, not by adding up the strings. Summing the blurb and the parameter
// under-reported by 5 tokens, because the schema is paid as JSON: the
// description gets escaped, and the parameter arrives with a `"doctrine":`
// key around it. A row's figure has to be what the model is actually sent, or
// it is another number nobody can trust — the failure this session already hit
// twice. State-independent by construction: it forces the doctrine on rather
// than asking the loadout, so the figure does not depend on the switch it
// describes.
func DossierSchemaTokens() int {
	r := &researchTool{}
	return infoTokens(addDoctrine(r.infoBase())) - infoTokens(r.infoBase())
}

// dossierMethodAddendum upgrades a helper's vetting to the two-axis discipline.
// Injected AFTER the standard method so the cycle stays; only the grading
// vocabulary deepens.
const dossierMethodAddendum = `
DOSSIER DISCIPLINE — this run produces a professional assessment. Two additions:

GRADING, two axes, every claim. Replace the TIER vocabulary with GRADE: a
letter for the SOURCE and a digit for the INFORMATION, judged separately.
  Source reliability:  A reliable (official/primary, track record) · B usually
  reliable · C fairly reliable · D not usually reliable · E unreliable ·
  F cannot be judged (new or unknown source).
  Information credibility: 1 confirmed by other INDEPENDENT sources · 2 probably
  true · 3 possibly true · 4 doubtful · 5 improbable · 6 cannot be judged.
  A1 = official and independently confirmed. F6 = honest ignorance. B2 is a
  perfectly respectable grade — most solid reporting lives there. Grade
  honestly: an inflated grade is a lie with a letter on it.

CIRCULAR REPORTING. Before counting a second source as confirmation, establish
its ULTIMATE ORIGIN. Ten outlets quoting one press release are ONE source at
one remove. Independence means different original observers, not different URLs.

QUERY HYGIENE. Web queries travel to the sites they reach and into their logs.
Never put the user's personal identifiers — name, email, exact location, or
anything that singles them out — into a query. Generalize the question first:
the medical pattern, not the person; the company class, not the account.

SAY HOW LIKELY, IN THE STANDARD WORDS. When you state a judgement rather than a
fact, express its likelihood with ONE of these seven terms and no others. This
is the UK PHIA Probability Yardstick; the percentages are what the terms mean,
not something to quote at the reader:
    Remote chance        >0% – ~5%
    Highly unlikely     ~10% – ~20%
    Unlikely            ~25% – ~35%
    Realistic possibility ~40% – <50%
    Likely / probable   ~55% – ~75%
    Highly likely       ~80% – ~90%
    Almost certain      ~95% – <100%
The gaps between the bands are deliberate: they are the room between one
judgement and the next, so do not straddle them. Never invent a number of your
own ("about 63% likely") — that is false precision and it is the single easiest
way to sound authoritative while being wrong.

SAY HOW SOUND THE BASIS IS — SEPARATELY. Likelihood and confidence are two
different things: probability is how likely the statement is to be true;
analytical confidence is how solid the foundation under that estimate is. A
well-founded "unlikely" and a shaky "unlikely" are not the same claim. Rate
confidence HIGH, MODERATE or LOW against the three PHIA criteria, and name
which one is dragging it down:
    Information base   — the quantity and quality of what you actually found
    Analytical rigour  — how hard you examined it, and whether you tested it
    Complexity and volatility — how fast-moving or tangled the subject is

LABEL WHAT KIND OF STATEMENT YOU ARE MAKING. Every line in your findings is one
of three things and must be readable as such: a FACT (something a source
states, with that source), an INFERENCE (your reasoning from those facts), or
an ASSUMPTION (something you are taking as given without evidence). Assumptions
are not a weakness — leaving them unlabelled is. State them, and say what would
break each one.

CONSIDER MORE THAN ONE ANSWER. Before settling, write down at least two
distinct, plausible explanations that could account for what you found, and say
what evidence would falsify each. If a single explanation was obvious from the
first search and you never looked for a rival, say so — that is a finding about
your own method, and it belongs in NOT ESTABLISHED.

ANALYTICAL INTEGRITY. Your assessment reports what the evidence supports, not
what the user appears to want, not what is comfortable, and not what would make
the run look worthwhile. If the honest answer is "the evidence does not settle
this", that IS the finding.
`

// dossierOutputContract replaces the standard contract's FINDINGS shape for
// dossier runs: same five headings (the parser stays one parser), GRADE
// replacing TIER.
var dossierOutputContract = strings.NewReplacer(
	"| TIER: <tier>", "| GRADE: <A-F><1-6>",
	`TIER must be one of, strongest first:
  primary_source    a commit, spec, source file, release note, or official doc
  config            a distro build file, package spec, or actual setting on disk
  multiple_reports  several independent reports naming a version
  single_claim      one README or one forum post. Weak. Label it honestly.
  unsourced         nothing was consulted; this is the model's prior knowledge.
                    THE WEAKEST. It may be perfectly true and it is still not
                    evidence, because nobody can check it and the model cannot
                    tell you where it came from.`,
	`GRADE is two characters: source reliability A-F, then information
credibility 1-6, as defined in DOSSIER DISCIPLINE above. Grade every claim;
a claim you cannot grade is F6 and belongs in NOT ESTABLISHED.`,
	"- Never present a single_claim as fact.",
	"- Never present anything below grade 2 as fact; C3 and weaker are leads, not findings.",
	"## CONFIDENCE\nExactly one word: proven | strong | plausible | speculative",
	`## CONFIDENCE
Two lines, in this order:
  LIKELIHOOD: one of the seven yardstick terms (remote chance / highly unlikely /
  unlikely / realistic possibility / likely / highly likely / almost certain),
  covering your lane's ANSWER above. Omit this line only if your lane produced
  no judgement at all, only facts.
  CONFIDENCE: HIGH, MODERATE or LOW — and in the same sentence, which of
  information base, analytical rigour, or complexity/volatility set that level.
A high likelihood on a low-confidence basis is a normal and honest result. The
two are separate claims; do not average them into one word.`,
).Replace(researchOutputContract)

// dossierDutiesFooter is appended to the tool's report on dossier runs: the
// gap round (bounded, so the loop cannot run away with the user's money) and
// the product format the synthesis must follow. The first %s is the gap-round
// duty for this call (see gapRoundDuty), the second the dossier directory.
const dossierDutiesFooter = `
## DOSSIER DUTIES — this was a dossier run, three more obligations

%s

2. THE PRODUCT. Assemble the assessment in exactly this shape:
   # All-Source Assessment: <the question>
   ## Key judgements — the direct answer first, three sentences or fewer. EVERY
      judgement carries a yardstick term (remote chance / highly unlikely /
      unlikely / realistic possibility / likely / highly likely / almost
      certain) AND an analytical confidence of HIGH, MODERATE or LOW with the
      reason for that level. Likelihood and confidence are separate claims:
      "highly likely, LOW confidence — one source, no corroboration" is a
      legitimate and useful judgement. Never merge them into one word.
   ## Findings — every claim with its two-axis source GRADE carried through
      unchanged, each marked FACT, INFERENCE or ASSUMPTION.
   ## Alternatives considered — the rival explanations and what would falsify
      each. If you tested none, say that.
   ## Sources tried — including the ones that returned nothing
   ## Not established — the intelligence gaps, stated plainly, never papered
      over. Say which key judgement each gap would move if it were filled.
   ## Recommended action — what the user should do next, one paragraph

   The two grading systems are not rivals and must both appear: the Admiralty
   letter+digit grades the SOURCE and its information; the yardstick and
   confidence rating express YOUR judgement built on them.

3. THE FILE. Write the complete dossier as markdown into a NEW file under
   %s (create the folder if missing), filename
   dossier-<YY-MM-DD-HH-MM>-<four-word-slug>.md, and tell the user the exact
   path. NEVER write it into the working folder: working folders end up in git
   repositories, and a private question must never end up in a public commit.
   In the conversation, give the bottom line and key findings only.
`

// DossierCallsPerQuestion is how many dossier calls one question may make: the
// run the user priced on the warning screen, and one follow-up.
const DossierCallsPerQuestion = 2

// DossierFollowUpSessions is the most a follow-up call can add to a dossier
// run in this mode, in sessions. The cost gate prints it, so it is computed
// from the same clamp reserveDossierCall applies.
func DossierFollowUpSessions(mode string) int {
	sessions, _, _, _ := RunShapeFor(DoctrineDossier, mode, ResearchMinAgents)
	return sessions
}

// dossierTurn is what one conversation has spent of its dossier allowance on
// the question currently being answered.
type dossierTurn struct {
	turn  string // id of the user message the calls belong to
	calls int
	mode  string // the first call's mode; the follow-up is held to it
}

var (
	dossierMu    sync.Mutex
	dossierTurns = map[string]*dossierTurn{}
)

// reserveDossierCall counts a dossier call against its question and reports
// which call this is. ok is false when the allowance is spent.
//
// GORILLA FIX (2026-10-05): audit finding O2. The report told the model "ONE
// follow-up call is the ceiling — the user priced this run at the warning
// screen, not an open loop", and nothing in Go counted anything: a second, a
// third and a tenth dossier call passed exactly the checks the first did. The
// ceiling was a sentence. The warning screen priced one run and the loop was
// open.
//
// A "question" is one user message: the allowance resets when the user speaks
// again, because that is the user deciding to spend more, which is theirs to
// decide. It does not reset on the model's own steps.
//
// firstMode is returned so the caller can hold the follow-up to the mode the
// user chose. Without that a parallel run could be followed by a supervised
// one, and the figure printed on the gate would be short by the auditors.
func reserveDossierCall(sessionID, turn, mode string) (ordinal int, firstMode string, ok bool) {
	dossierMu.Lock()
	defer dossierMu.Unlock()
	t := dossierTurns[sessionID]
	if t == nil || t.turn != turn {
		t = &dossierTurn{turn: turn, mode: mode}
		dossierTurns[sessionID] = t
	}
	if t.calls >= DossierCallsPerQuestion {
		return t.calls, t.mode, false
	}
	t.calls++
	return t.calls, t.mode, true
}

// dossierTurnKey identifies the question a tool call belongs to: the id of the
// most recent user message in the conversation. An unreadable store yields "",
// which still counts — per conversation instead of per question, the stricter
// of the two, since the failure must not be the thing that reopens the loop.
func (r *researchTool) dossierTurnKey(ctx context.Context, sessionID string) string {
	if r.messages == nil {
		return ""
	}
	msgs, err := r.messages.List(ctx, sessionID)
	if err != nil {
		return ""
	}
	key := ""
	for _, m := range msgs {
		if m.Role == message.User {
			key = m.ID
		}
	}
	return key
}

// gapRoundDuty is item 1 of the dossier duties, worded for the call it is
// attached to. The first call is told the follow-up is optional and what the
// tool will do to it; the follow-up is told there is no third.
func gapRoundDuty(ordinal int, mode string) string {
	if ordinal >= DossierCallsPerQuestion {
		return `1. GAP ROUND — DONE. This call WAS the follow-up. The research tool will
   refuse another dossier call for this question, so do not make one. Whatever
   is still open goes under "Not established", stated plainly.`
	}
	return fmt.Sprintf(`1. GAP ROUND — OPTIONAL, ONCE. Collect every NOT ESTABLISHED entry above. If
   any of them is LOAD-BEARING for the answer, you may call the research tool
   ONCE more: doctrine="dossier", roles chosen from the dossier role ids to
   target the named gaps, and the gaps pasted into context. The tool enforces
   the bound: the follow-up runs %d helpers in %s mode (at most %d more
   sessions) whatever you pass, and a call after it is refused. The user was
   shown that ceiling on the warning screen. If the gaps are not load-bearing,
   say so and skip the round — skipping costs nothing and is often right.`,
		ResearchMinAgents, mode, DossierFollowUpSessions(mode))
}

// dossierHelperTools is the toolset of a dossier helper: the web tools and
// nothing that reads this machine.
//
// GORILLA FIX (2026-10-05): audit finding O1, the enforced half. Removing the
// LOCAL lane and telling helpers the machine is out of bounds would still have
// left every dossier helper holding find and view. The same list that defines
// the egress grant defines what a dossier helper may hold, so a tool added to
// research helpers later does not reach dossier runs by accident.
func dossierHelperTools(all []tools.BaseTool) []tools.BaseTool {
	allowed := map[string]bool{}
	for _, name := range researchEgressTools() {
		allowed[name] = true
	}
	var kept []tools.BaseTool
	for _, t := range all {
		if allowed[t.Info().Name] {
			kept = append(kept, t)
		}
	}
	return kept
}

// checkContract reports which required headings a reply is missing. A helper
// that ignored the contract is reported as such rather than quietly folded into
// the synthesis — a malformed reply read as a finding is how a guess becomes a
// fact.
func checkContract(reply string) []string {
	// GORILLA FIX (2026-10-11): headings are matched as heading LINES. This was
	// a substring test, so a reply that merely mentioned "## FINDINGS" in a
	// sentence, or a heading word inside a quoted page, passed as structured.
	var missing []string
	for _, h := range parseLane(reply).Missing {
		missing = append(missing, "## "+h)
	}
	return missing
}

func (r *researchTool) Run(ctx context.Context, call tools.ToolCall) (tools.ToolResponse, error) {
	// GORILLA OVERRIDE (2026-08-23): ROADMAP item 2. Helper rows survive their
	// own goroutine and are cleared together here, when the run this user asked
	// for is over and its result has been handed back. That is the scope that
	// matches what the rows are FOR: seeing what a run did. Clearing them lane by
	// lane, as the old per-helper defer did, meant a lane finishing looked
	// identical to a lane never existing.
	defer UnregisterSubAgentsForCall(call.ID)
	// ROADMAP item 5: persist the helper durations this run measured. Once per
	// run, not once per helper, so ten lanes cost one write.
	defer config.FlushHelperTiming()

	var params ResearchParams
	if err := json.Unmarshal([]byte(call.Input), &params); err != nil {
		return tools.NewTextErrorResponse(fmt.Sprintf("error parsing parameters: %s", err)), nil
	}
	if strings.TrimSpace(params.Question) == "" {
		return tools.NewTextErrorResponse("question is required"), nil
	}
	plan, planErr := cleanPlan(params.Plan)
	if planErr != "" {
		return tools.NewTextErrorResponse(planErr), nil
	}

	// GORILLA OVERRIDE: the dossier is user-armed, never model-volunteered.
	// The schema only offers it when the /context row is on, but a model can
	// pass any string — so the gate is enforced here too, with the fix named.
	params.Doctrine = strings.ToLower(strings.TrimSpace(params.Doctrine))
	if params.Doctrine == "standard" {
		params.Doctrine = ""
	}
	if params.Doctrine != "" && params.Doctrine != "dossier" {
		return tools.NewTextErrorResponse(fmt.Sprintf("unknown doctrine %q — use \"standard\" or \"dossier\"", params.Doctrine)), nil
	}
	if params.Doctrine == "dossier" && !config.LoadoutEnabled(config.DossierComponentID) {
		return tools.NewTextErrorResponse("the dossier doctrine is not armed on this install. The USER must switch on \"" +
			config.DossierRowName + "\" in /context (it costs real money, so it ships off). Run standard research instead, or tell the user how to arm it."), nil
	}

	want := params.Agents
	var clampNote string
	switch {
	case want == 0:
		want = ResearchDefaultAgents
	case want < ResearchMinAgents:
		clampNote = fmt.Sprintf("(raised from %d to the %d-agent minimum: fewer than four lanes does not cover the ground)", want, ResearchMinAgents)
		want = ResearchMinAgents
	case want > ResearchMaxAgents:
		clampNote = fmt.Sprintf("(lowered from %d to the %d-agent maximum: past ten the synthesis degrades)", want, ResearchMaxAgents)
		want = ResearchMaxAgents
	}

	sessionID, messageID := tools.GetContextValues(ctx)
	if sessionID == "" || messageID == "" {
		return tools.ToolResponse{}, fmt.Errorf("session_id and message_id are required")
	}

	// GORILLA OVERRIDE: the same helper-leash the agent tool honours. A research
	// run spawns several helpers, so it is checked ONCE for the whole run rather
	// than per helper — a run that can only half-happen is worse than one that
	// does not start, because a partial investigation still reads like a
	// complete one.
	switch limit := config.MaxSubAgents(); {
	case limit == config.SubAgentsNuclear:
		return tools.NewTextErrorResponse("Sub-agents are OFF (helper leash is 0, the default Economy mode). Research helpers cannot run. Investigate with the direct tools, or re-enable helpers in /context."), nil
	case limit != config.SubAgentsUnlimited:
		if ok, used := reserveSubAgentSpawn(sessionID, limit); !ok {
			return tools.NewTextErrorResponse(fmt.Sprintf("Helper-agent limit reached for this turn (%d used of %d allowed). Investigate with the direct tools instead.", used, limit)), nil
		}
		if want > limit {
			clampNote = strings.TrimSpace(clampNote + fmt.Sprintf(" (further limited to %d by the helper-leash in /context)", limit))
			want = limit
		}
		if want < ResearchMinAgents {
			return tools.NewTextErrorResponse(fmt.Sprintf("The helper-leash allows %d helper(s); research needs at least %d to cover the ground. Raise the leash in /context or investigate with the direct tools.", limit, ResearchMinAgents)), nil
		}
	}

	mode := strings.ToLower(strings.TrimSpace(params.Mode))
	switch mode {
	case "", ModeParallel, "concurrent":
		mode = ModeParallel
	case ModeSequential, ModeSupervised:
	default:
		return tools.NewTextErrorResponse(fmt.Sprintf(
			"unknown mode %q. Use %q (one at a time, slowest, easiest to follow), %q (default) or %q (each blind lane audited by a second agent before you see it).",
			params.Mode, ModeSequential, ModeParallel, ModeSupervised)), nil
	}

	// GORILLA FIX (2026-10-05): audit finding O2. The dossier ceiling, enforced.
	// Counted AFTER every other refusal so a call that was never going to run
	// does not spend the allowance, and BEFORE the roles are chosen because a
	// follow-up is held to the minimum helper count and to the first call's
	// mode. See reserveDossierCall.
	dossierCall := 0
	if params.Doctrine == DoctrineDossier {
		ordinal, firstMode, ok := reserveDossierCall(sessionID, r.dossierTurnKey(ctx, sessionID), mode)
		if !ok {
			return tools.NewTextErrorResponse(fmt.Sprintf(
				"The dossier ceiling for this question is reached: it has had its run and its one follow-up "+
					"(%d dossier calls). Nothing was started and nothing was spent by this call. Assemble the "+
					"dossier from the findings you already have and list what is still open under "+
					"\"Not established\". If the user wants more collected, that is their decision: they can "+
					"ask again.", DossierCallsPerQuestion)), nil
		}
		dossierCall = ordinal
		if ordinal > 1 {
			if want > ResearchMinAgents {
				clampNote = strings.TrimSpace(clampNote + fmt.Sprintf(" (follow-up call: held to %d helpers, lowered from %d)", ResearchMinAgents, want))
				want = ResearchMinAgents
			}
			if mode != firstMode {
				clampNote = strings.TrimSpace(clampNote + fmt.Sprintf(" (follow-up call: run in %s mode like the first call, not %s)", firstMode, mode))
				mode = firstMode
			}
		}
	}

	roles, roleNote := selectRolesFor(params.Doctrine, params.Roles, want)
	if len(roles) == 0 {
		return tools.NewTextErrorResponse("no usable roles selected"), nil
	}
	// Sequential is simply concurrency of 1 — same scheduler, so the modes
	// cannot drift apart as the code changes.
	inFlight := ResearchMaxInFlight
	if mode == ModeSequential {
		inFlight = 1
	}

	started := time.Now()
	var out strings.Builder
	fmt.Fprintf(&out, "# Research: %s\n\n", strings.TrimSpace(params.Question))
	if len(plan) > 0 {
		out.WriteString("The plan every helper was given:\n")
		for i, q := range plan {
			fmt.Fprintf(&out, "%d. %s\n", i+1, q)
		}
		out.WriteString("\n")
	}
	switch mode {
	case ModeSequential:
		fmt.Fprintf(&out, "%d helpers, one at a time. %s %s\n\n", len(roles), clampNote, roleNote)
	case ModeSupervised:
		// GORILLA FIX: was len(roles)*2 and "EACH audited". Supervision covers
		// the blind lanes only — the verifier and completeness lanes read the
		// others' work and are never audited themselves. Saying "each" over an
		// unaudited verifier is the confident-wrong-answer failure this layer
		// exists to catch.
		audited := auditableLanes(roles)
		fmt.Fprintf(&out, "%d helpers (up to %d at a time), %d of %d lanes audited by their own supervisor before you see it — %d sessions in total. %s %s\n\n",
			len(roles), inFlight, audited, len(roles), len(roles)+audited, clampNote, roleNote)
	default:
		fmt.Fprintf(&out, "%d helpers, up to %d at a time. %s %s\n\n", len(roles), inFlight, clampNote, roleNote)
	}

	// Two waves. Everything that can work blind goes first, concurrently;
	// the roles that must READ the others (verifier, completeness critic) go
	// second, once there is something to read. Splitting on that dependency is
	// the only ordering this actually needs.
	results := make([]laneOutcome, len(roles))
	var mu sync.Mutex
	var supervisorSpend helperSpend

	// GORILLA FIX 2026-08-14: every helper is REGISTERED BEFORE it queues.
	//
	// Registration used to happen inside runHelper, which a goroutine only
	// reaches after winning a semaphore slot. So a helper waiting its turn was
	// alive, spawned, and completely invisible — missing from /tasks, missing
	// from the status count, and impossible to kill. That is why a run of 10
	// showed 4 and looked broken.
	//
	// It also meant the Nuclear Option did not work: killing the visible
	// helpers released their slots, which let the queued ones start. Now every
	// helper owns a cancellable context from the moment it exists, so killing a
	// QUEUED helper stops it before it ever spends a token.
	//
	// GORILLA FIX (2026-10-05): audit finding S16. On a cancelled context the
	// launch loop did `return`, which skipped wg.Wait(). Helpers already started
	// were still running and still writing results[i] while Run went on to read
	// results for the receipt: a data race, and a helper's spend that could be
	// missed on exactly the path (the user pressed X) where the accounting has
	// already been lost twice. launchWave stops launching and still waits.
	runWave := func(idxs []int, peers string) {
		sem := make(chan struct{}, inFlight)
		launchWave(ctx, idxs, func(i int) {
			hctx, hcancel := context.WithCancel(ctx)
			defer hcancel()
			entry := RegisterSubAgentState(
				helperSessionID(call.ID, roles[i]), sessionID, call.ID,
				helperLabel(roles[i]), SubAgentQueued, hcancel)
			// NO per-helper unregister. It used to fire the instant this
			// goroutine returned, microseconds after the state was set to
			// DONE, so a finished lane vanished instead of being shown as
			// finished. Rows for the whole call are purged together when
			// Run returns; see UnregisterSubAgentsForCall.

			// Wait for a slot, but stay killable while waiting.
			select {
			case sem <- struct{}{}:
			case <-hctx.Done():
				SetSubAgentState(entry.ID, SubAgentKilled)
				results[i] = laneOutcome{err: hctx.Err()}
				return
			}
			defer func() { <-sem }()

			SetSubAgentState(entry.ID, SubAgentRunning)
			prompt := buildPrompt(roles[i], params.Question, params.Context, peers, i, len(roles), params.Doctrine, plan...)
			reply, spend, err := r.runHelper(hctx, sessionID, call.ID, roles[i], prompt, entry.ID, params.Doctrine)
			switch {
			case err != nil && hctx.Err() != nil:
				SetSubAgentState(entry.ID, SubAgentKilled)
			case err != nil:
				SetSubAgentState(entry.ID, SubAgentFailed)
			default:
				SetSubAgentState(entry.ID, SubAgentDone)
			}
			results[i] = laneOutcome{reply: reply, err: err, spend: spend}
		})
	}

	var firstWave, secondWave []int
	for i, role := range roles {
		if rolePeeksAtOthers(role.ID) {
			secondWave = append(secondWave, i)
		} else {
			firstWave = append(firstWave, i)
		}
	}

	// ONE PROMPT FOR THE WHOLE RUN. See permission.fleetGrants.
	//
	// ROADMAP item 4. Every helper carries web_search and web_fetch, and both
	// set a per-item GrantKey (the query, the URL). Ten helpers therefore asked
	// ten different questions, and answering them did not help, because the
	// eleventh query was a different question again. The owner's ruling on
	// 2026-08-23 was that this is ridiculous and one approval should cover the
	// batch, which is what every comparable tool does.
	//
	// Asked BEFORE the first wave, so the cost of declining is one prompt
	// rather than a half-started run. Declining is NOT declining the run: it
	// falls back to the old per-query prompts, which is what the wording says.
	if fleetTools := researchEgressTools(); len(fleetTools) > 0 {
		if r.permissions.Request(permission.CreatePermissionRequest{
			SessionID:   sessionID,
			ToolName:    ResearchToolName,
			Action:      "egress",
			Description: researchFleetPrompt(len(roles), fleetTools),
			// Stable across runs ON PURPOSE: the query would make every run a
			// new question and put us straight back where we started. This is
			// what makes "Allow for session" mean "stop asking me about
			// research runs" rather than "stop asking me about this one".
			GrantKey: "research:egress",
			Egress:   true,
		}) {
			r.permissions.GrantFleet(sessionID, fleetTools)
			// The grant must not outlive the run it was granted for.
			defer r.permissions.RevokeFleet(sessionID)
		}
	}

	runWave(firstWave, "")

	// SUPERVISION. One auditor per lane, in parallel, each reading only that
	// lane. Runs before the peeking roles so the verifier reads audited work.
	audits := make([]string, len(roles))
	if mode == ModeSupervised {
		var wg sync.WaitGroup
		sem := make(chan struct{}, inFlight)
		for _, i := range firstWave {
			if results[i].err != nil || strings.TrimSpace(results[i].reply) == "" {
				continue // nothing to audit; the lane is already reported as failed
			}
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				defer logging.RecoverPanic("research-supervisor", nil)
				sup := researchRole{ID: "supervisor:" + roles[i].ID, Title: "SUPERVISOR"}

				// Supervisors are helpers too: visible while queued, killable
				// before they start, and shown with their own state.
				hctx, hcancel := context.WithCancel(ctx)
				defer hcancel()
				entry := RegisterSubAgentState(
					helperSessionID(call.ID, sup), sessionID, call.ID,
					helperLabel(sup)+" · "+roles[i].ID, SubAgentQueued, hcancel)
				// Same as the helper lanes above: terminal rows stay until the
				// whole call is purged, so a finished supervisor is visible as
				// finished rather than simply gone.

				select {
				case sem <- struct{}{}:
				case <-hctx.Done():
					SetSubAgentState(entry.ID, SubAgentKilled)
					audits[i] = "**SUPERVISION CANCELLED — this lane is UNAUDITED**"
					return
				}
				defer func() { <-sem }()

				SetSubAgentState(entry.ID, SubAgentRunning)
				reply, spend, err := r.runHelper(hctx, sessionID, call.ID, sup,
					supervisorPrompt(roles[i], params.Question, results[i].reply), entry.ID, params.Doctrine)
				// GORILLA FIX (2026-08-23): bill the spend BEFORE the early
				// return. A supervisor that failed still burned tokens getting
				// there, and returning here skipped the add entirely, so its
				// cost vanished from the receipt. Second leak of the same shape
				// as runHelper's zeroed error returns, found the same hour.
				mu.Lock()
				supervisorSpend.add(spend)
				mu.Unlock()

				if err != nil {
					if hctx.Err() != nil {
						SetSubAgentState(entry.ID, SubAgentKilled)
					} else {
						SetSubAgentState(entry.ID, SubAgentFailed)
					}
					// An audit that did not happen must not read as approval.
					audits[i] = "**SUPERVISION FAILED: this lane is UNAUDITED: " + err.Error() + "**"
					return
				}
				SetSubAgentState(entry.ID, SubAgentDone)
				audits[i] = strings.TrimSpace(reply)
			}(i)
		}
		wg.Wait()
	}

	if len(secondWave) > 0 {
		runWave(secondWave, peerDigest(roles, results, audits, firstWave))
	}

	// One write for the whole run: N goroutines doing read-modify-write on the
	// parent session would lose costs, and under-reporting spend is the wrong
	// direction to be wrong in.
	//
	// GORILLA FIX (2026-08-17): TOKENS are rolled up too, and the write no
	// longer depends on cost being non-zero.
	//
	// MEASURED on a real run: eight helpers burned 248,122 input and 32,622
	// output tokens — 280,744 — while the status bar read "13.3K in / 630 out,
	// spent $0.00" and never moved. Two failures stacked. Helper tokens were
	// never aggregated at all, only cost; and on a free or flat-rate tier every
	// helper's cost is legitimately 0.00, so `if total > 0` skipped the write
	// entirely and the one number that could have warned the user was
	// structurally incapable of changing. The owner noticed by doing the
	// arithmetic in his head and was within 7% of the truth — which is the
	// wrong way for anyone to learn what they just spent.
	//
	// This project's whole argument is that tokens are a recurring bill for
	// people who cannot afford surprises. Under-reporting a run by a factor of
	// twenty is the worst bug available to it.
	total := supervisorSpend
	for _, o := range results {
		total.add(o.spend)
	}
	if total.cost > 0 || total.inTokens > 0 || total.outTokens > 0 {
		// GORILLA FIX (2026-08-23): the accounting write MUST outlive the
		// cancellation of the thing being accounted for.
		//
		// This used ctx. Killing a run therefore meant Get returned
		// context.Canceled, err == nil was false, the whole block was skipped,
		// and the Save error was discarded by `_, _ =` anyway. So pressing X on
		// a run that had already spent real money erased every trace of it: the
		// session total stayed where it was and nothing anywhere recorded the
		// spend.
		//
		// Measured 2026-08-23 on a live run: $6.70 across eighteen helper
		// sessions, none of it yet on the parent. That is what would have been
		// silently dropped.
		//
		// The comment above says under-reporting a run is the worst bug
		// available to this project. This is that bug through a different door,
		// and the fix for the first one was what failed: an accounting write
		// tied to the lifetime of the work it was accounting for.
		writeCtx := context.WithoutCancel(ctx)
		if parent, err := r.sessions.Get(writeCtx, sessionID); err == nil {
			// GORILLA FIX (2026-08-23): the CUMULATIVE fields, not the gauge.
			//
			// This did `parent.PromptTokens += total.inTokens`. Those two
			// fields are CURRENT CONTEXT OCCUPANCY: assigned, never
			// accumulated, because the footer and sidebar divide their sum by
			// the model's context window. The comment at agent.go:819 spells
			// this out and warns in terms that describe what then happened:
			// "a running total would climb past 100% and sit there showing a
			// false warning".
			//
			// Measured 2026-08-23 on a run of eighteen helpers: a conversation
			// holding about 14K of real context reported "1.2M (115%)" in the
			// footer and a red "Context: 229%". The helpers' 1,121,961 prompt
			// tokens had been added to the gauge. Nothing was over-full; the
			// only thing wrong was the number, and a false context warning
			// invites a user to compact a conversation that does not need it.
			//
			// CumulativePromptTokens exists for exactly this: the 2026-08-19
			// fix separated "what is in the window now" from "what this
			// conversation has spent in total" precisely so a lifetime total
			// could be recorded without breaking the gauge. Cost keeps `+=`
			// because Cost has always been a lifetime total.
			parent.Cost += total.cost
			parent.CumulativePromptTokens += total.inTokens
			parent.CumulativeCompletionTokens += total.outTokens
			if _, err := r.sessions.Save(writeCtx, parent); err != nil {
				// Not silent. If the ledger cannot be written the user is
				// entitled to know the number they are looking at is short.
				logging.Error("could not record what this research run spent",
					"error", err, "session", sessionID,
					"cost", total.cost, "in_tokens", total.inTokens,
					"out_tokens", total.outTokens)
			}
		} else {
			logging.Error("could not load the session to record research spend",
				"error", err, "session", sessionID, "cost", total.cost)
		}
	}

	// THE RECEIPT. Printed at the end of every run, for the user AND for the
	// model reading its own tool result.
	//
	// The owner, 2026-08-23, after a run that cost $7.64 and processed almost
	// twelve million tokens while the footer read $0.01: "we need to print this
	// as well in the prompt... the total transparency... that should keep
	// everyone honest."
	//
	// Both audiences matter. The user gets a bill they can check. The model
	// gets told what its own fan-out actually cost, in the same turn, which is
	// the only moment it can act on it.
	// COUNTED, not forecast. SupervisedSessions() exists and is accurate, but a
	// receipt must report what actually ran: a forecast in a bill is how "at 10
	// helpers the user was billed for two whole sessions that never run" got
	// printed, per the comment on that very function. An audit that failed or
	// was killed leaves an empty string here and is correctly not billed as a
	// session.
	ranSessions := len(roles)
	for _, a := range audits {
		if strings.TrimSpace(a) != "" {
			ranSessions++
		}
	}
	// The receipt and the synthesis duty are written at the END of this report,
	// after the lane reports, not here. Placed at the top they landed between
	// the header and the first lane, which is where the reader is looking for
	// findings, and the bill scrolled away before the answer existed.
	//
	// Report in role order, not completion order, so the output is the same
	// every run and diffable.
	completed, failed := 0, 0
	// The evidence check (research_evidence.go): each lane's claims against
	// what that lane's helper actually fetched.
	parses := make([]laneParse, len(roles))
	fetches := make([]map[string]string, len(roles))
	for i := range parses {
		parses[i] = parseLane("") // a lane that failed is recorded as uncovered
	}
	evidenceProblems := 0
	for i, role := range roles {
		o := results[i]
		fmt.Fprintf(&out, "## %s\n\n", role.Title)
		switch {
		case o.err != nil:
			failed++
			fmt.Fprintf(&out, "**HELPER FAILED — no findings from this lane.** %s\n\n", o.err)
			out.WriteString("Treat this lane as UNCOVERED when you synthesise; do not assume the others compensate.\n\n---\n\n")
			continue
		case strings.TrimSpace(o.reply) == "":
			failed++
			out.WriteString("**HELPER RETURNED NOTHING — lane UNCOVERED.**\n\n---\n\n")
			continue
		}
		completed++
		if missing := checkContract(o.reply); len(missing) > 0 {
			fmt.Fprintf(&out, "**Contract not followed — missing %s. Read this reply with suspicion; unstructured findings carry no evidence tiers.**\n\n",
				strings.Join(missing, ", "))
		}
		parses[i] = parseLane(o.reply)
		fetches[i] = laneFetches(ctx, r.messages, helperSessionID(call.ID, role))
		laneFindings := auditLane(parses[i], fetches[i], params.Doctrine)
		evidenceProblems += len(laneFindings)
		writeEvidenceSection(&out, parses[i], laneFindings, r.messages != nil)
		out.WriteString(strings.TrimSpace(o.reply))
		if a := strings.TrimSpace(audits[i]); a != "" {
			out.WriteString("\n\n### Supervisor audit of this lane\n\n")
			out.WriteString(a)
		}
		out.WriteString("\n\n---\n\n")
	}

	fmt.Fprintf(&out, "## Synthesis is YOUR job\n\n")
	fmt.Fprintf(&out, "%d of %d helpers reported", completed, len(roles))
	if failed > 0 {
		fmt.Fprintf(&out, "; %d failed and those lanes are UNCOVERED", failed)
	}
	out.WriteString(".\n\nBefore answering the user:\n" +
		"1. Check at least one load-bearing claim yourself. Helpers are confidently wrong at a rate that matters.\n" +
		"2. Carry evidence tiers through. A `single_claim` stays a single claim when you repeat it.\n" +
		"3. Say what nobody established. A gap reported is cheaper than a gap discovered later.\n" +
		"4. If the honest answer is no, give it plainly rather than offering hope.\n")
	if evidenceProblems > 0 {
		fmt.Fprintf(&out, "5. The evidence check found %d problem(s), listed under their lanes. Those claims are UNSUPPORTED: "+
			"drop them, or fetch the page and confirm them yourself before you repeat them.\n", evidenceProblems)
	}

	// GORILLA OVERRIDE (2026-08-18): save the graded findings to disk NOW, from
	// Go, before the model is asked to assemble anything. A run on 2026-08-17
	// burned ~850,000 tokens, produced verified findings, announced "writing the
	// dossier now" and died with the orchestrator's context at 145% — nothing
	// was written. See research_salvage.go for the full account. The work must
	// survive the write-up step failing, because on a slow link that failure is
	// routine rather than exceptional.
	replies := make([]string, len(results))
	for i, o := range results {
		replies[i] = o.reply
	}
	saved := writeRawFindings(params.Question, roles, replies, audits, params.Doctrine, call.ID)
	if record := writeEvidenceRecord(saved, params.Question, params.Doctrine, call.ID, roles, parses, fetches); record != "" {
		logging.Info("research evidence record saved", "path", record)
	}
	if saved != "" {
		fmt.Fprintf(&out, "\n## Findings already saved\n\n"+
			"Every lane's report is on disk at:\n\n    %s\n\n"+
			"That happened automatically, before you were asked to do anything, so this run "+
			"cannot be lost by a failure further down. If you run out of context while "+
			"writing the answer, say so plainly and tell the user to run "+
			"`/osint --recover` — it writes up any saved run, a standard one included, from "+
			"these findings on a model with a larger window. Do NOT silently produce a "+
			"shortened answer instead.\n",
			saved)
	}

	if params.Doctrine == DoctrineDossier {
		fmt.Fprintf(&out, dossierDutiesFooter, gapRoundDuty(dossierCall, mode), config.DossierDir())
	}

	// GORILLA FIX (2026-10-05): audit findings O3 and S15. What this run really
	// used is remembered, so the next cost screen can show a measured size
	// beside its forecast instead of a figure typed from one run in August.
	recordResearchRun(ranSessions, completed, len(roles), total, time.Since(started))

	// The receipt travels as metadata too, so the UI can put the total in red
	// without parsing prose back out of the report.
	// LAST. The owner, 2026-08-23: "if I were me, I would actually add all this
	// AT THE END OF THE RESEARCH... right under the bottom line."
	writeSynthesisDuty(&out)
	writeResearchReceipt(&out, total, len(roles), ranSessions)

	return tools.WithResponseMetadata(
		tools.NewTextResponse(out.String()),
		newResearchReceipt(total, len(roles), ranSessions),
	), nil
}

// runHelper spawns one helper in its own session, registered so the user can
// see it in /tasks and kill it.
func (r *researchTool) runHelper(ctx context.Context, parentSessionID, callID string, role researchRole, prompt string, registryID string, doctrine string) (string, helperSpend, error) {
	// A dossier helper (and its supervisor) holds the web tools only. See
	// dossierHelperTools.
	helperTools := ResearchAgentTools(r.lspClients, r.permissions)
	if doctrine == DoctrineDossier {
		helperTools = dossierHelperTools(helperTools)
	}
	helper, err := NewAgent(researchAgentName(), r.sessions, r.messages, helperTools)
	if err != nil {
		return "", helperSpend{}, fmt.Errorf("could not create helper: %w", err)
	}

	// GORILLA OVERRIDE: the session id MUST be unique per helper.
	//
	// CreateTaskSession stores its toolCallID argument as the session's PRIMARY
	// KEY (internal/session/session.go:56). The `agent` tool spawns exactly one
	// helper per tool call, so passing call.ID there is safe. This tool spawns
	// up to ten per call: passing the same call.ID meant the first INSERT won
	// and the other nine failed on a UNIQUE constraint.
	//
	// Measured 2026-08-14 on a supervised run with agents=10: 9 of 10 helpers
	// died, the survivor returned unsupported speculation, and the whole
	// investigation was worthless while looking like it had run. Suffixing with
	// the role keeps the id traceable back to the tool call and unique, because
	// selectRoles deduplicates roles and supervisors carry a "supervisor:"
	// prefix.
	helperSession, err := r.sessions.CreateTaskSession(ctx, helperSessionID(callID, role), parentSessionID, "Research: "+role.ID)
	if err != nil {
		return "", helperSpend{}, fmt.Errorf("could not create helper session: %w", err)
	}
	// GORILLA FIX (2026-08-17): tell the permission service this helper belongs
	// to the user's conversation, so one "allow for session" covers the run
	// instead of every lane asking the same question again.
	r.permissions.RegisterChildSession(helperSession.ID, parentSessionID)
	tools.LinkHelperSession(helperSession.ID, parentSessionID)

	// GORILLA FIX 2026-08-14: registration moved OUT to the caller, which
	// registers before queueing for a slot. Registering here meant a helper
	// waiting its turn did not exist as far as /tasks or the kill switch were
	// concerned. registryID is the handle the caller already created; it is
	// carried in so the label and the session stay traceable to one another.
	//
	// The LABEL, not the prompt, is what gets registered: /tasks truncates that
	// string, and every research prompt opens with "You are helper N of M in a
	// research investigation", so all lanes used to render identically and the
	// user could not tell which one to kill.
	_ = registryID

	done, err := helper.Run(ctx, helperSession.ID, prompt)
	if err != nil {
		// The session exists, so read what it spent rather than reporting zero.
		return "", r.spendOf(ctx, helperSession.ID), fmt.Errorf("could not start helper: %w", err)
	}
	result := <-done
	if result.Error != nil {
		// A HELPER THAT RAN AND FAILED HAS SPENT MONEY, usually more than one
		// that succeeded: a rate-limit failure means five retries, each paying
		// for the whole context again. Reporting zero here is what made a
		// receipt read $3.54 against $10.42 actually spent.
		return "", r.spendOf(ctx, helperSession.ID), fmt.Errorf("helper failed: %w", result.Error)
	}
	if result.Message.Role != message.Assistant {
		return "", r.spendOf(ctx, helperSession.ID), fmt.Errorf("helper returned no assistant message")
	}

	// Report the spend; the CALLER adds it up once. Doing the read-modify-write
	// on the parent session here would race with every other helper and lose
	// costs — /usage would under-report exactly when a run was most expensive.
	//
	// Tokens travel with the cost: on a free tier the cost is 0.00 however much
	// was burned, so tokens are the only honest signal there is.
	spent := r.spendOf(ctx, helperSession.ID)

	reply := result.Message.Content().String()
	if strings.TrimSpace(reply) == "" {
		return "", spent, fmt.Errorf("helper returned an empty reply")
	}
	return reply, spent, nil
}

// launchWave runs work(i) for every index, each in its own goroutine, and
// returns only when every goroutine it started has returned. A cancelled
// context stops further launches; it never stops the waiting. See the S16 note
// at runWave for what returning early cost.
func launchWave(ctx context.Context, idxs []int, work func(i int)) {
	var wg sync.WaitGroup
	for _, i := range idxs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer logging.RecoverPanic("research-wave", nil)
			work(i)
		}(i)
	}
	wg.Wait()
}

// helperSpend is what one helper consumed. Cost alone is not enough: on a free
// or flat-rate tier it is always 0.00, and a user watching only that number
// would see a 280,000-token run report nothing at all.
type helperSpend struct {
	// toolCalls is how many tool invocations this helper made. Reported
	// because it is the thing that explains the token count: every tool result
	// lands in the context and is re-sent on every later turn, so a run with
	// many calls pays for them repeatedly.
	toolCalls int64
	cost      float64
	inTokens  int64
	outTokens int64
}

func (h *helperSpend) add(o helperSpend) {
	h.cost += o.cost
	h.inTokens += o.inTokens
	h.outTokens += o.outTokens
	h.toolCalls += o.toolCalls
}

// helperSessionID derives a UNIQUE session id per helper. See the note at the
// CreateTaskSession call: the id is a primary key, and sharing it across
// helpers is what killed 9 of 10 on 2026-08-14.
func helperSessionID(callID string, role researchRole) string {
	return callID + "-" + role.ID
}

// helperLabel is what /tasks shows. Not the prompt: every research prompt opens
// identically, so the list rendered as ten copies of the same line.
func helperLabel(role researchRole) string {
	if role.Title != "" {
		return "research · " + role.Title
	}
	return "research · " + role.ID
}

// researchAgentName picks which configured agent the helpers run as.
//
// GORILLA OVERRIDE: config.AgentResearch is new, so every config written before
// it exists has no "research" entry — and createAgentProvider returns
// "agent research not found" for a missing one. Without this fallback the tool
// fails EVERY lane on EVERY pre-existing install, which is the worst possible
// shape of bug: the feature looks implemented, ships, and does nothing but
// print six failures. Found by checking a real config before testing, not by
// reasoning about it.
//
// Falls back to AgentTask because that is the existing cheap read-only helper
// model and is present in every config. A user who wants research on a
// different model adds an "research" entry and it is picked up automatically.
func researchAgentName() config.AgentName {
	if cfg := config.Get(); cfg != nil {
		if _, ok := cfg.Agents[config.AgentResearch]; ok {
			return config.AgentResearch
		}
	}
	return config.AgentTask
}

func NewResearchTool(
	Sessions session.Service,
	Messages message.Service,
	LspClients map[string]*lsp.Client,
	Permissions permission.Service,
) tools.BaseTool {
	return &researchTool{
		sessions:    Sessions,
		messages:    Messages,
		lspClients:  LspClients,
		permissions: Permissions,
	}
}

// researchEgressTools names the tools a fleet grant covers. The list is
// deliberately explicit rather than derived from the helper loadout: a tool
// added to helpers later must be a decision to widen this prompt, not a silent
// consequence of an unrelated change.
func researchEgressTools() []string {
	return []string{tools.WebSearchToolName, tools.FetchToolName}
}

// researchFleetPrompt is the sentence the user actually approves.
//
// It states the widening rather than burying it. The searches are written by
// the model as the run goes, partly from pages the run has just read, so this
// is consent to a category that cannot be read in advance. That is a real
// trade and the only honest way to offer it is to say so on the dialog.
func researchFleetPrompt(helpers int, toolNames []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "This research run will start **%d helpers**, and each one can search the web and fetch pages.\n\n", helpers)
	// GORILLA FIX (2026-10-05): audit finding S12. The names were joined with
	// "` and `" inside a bare **%s**, so the first and last backtick were never
	// written and the dialog rendered "**web_search` and `web_fetch**".
	quoted := make([]string, len(toolNames))
	for i, name := range toolNames {
		quoted[i] = "`" + name + "`"
	}
	fmt.Fprintf(&b, "Approving here covers %s for every helper in this run, so you are asked once instead of once per search.\n\n", strings.Join(quoted, " and "))
	b.WriteString("**What you are approving.** The search terms and page addresses are written by the model as it works, some of them from pages it reads during the run. So this approves the *activity*, not a list you can read now.\n\n")
	b.WriteString("Nothing else is covered: files, commands and every other tool still ask as normal, and this ends when the run ends.\n\n")
	b.WriteString("**Allow for session** stops the question for later research runs too.\n\n")
	b.WriteString("**Deny** does not cancel the run. It falls back to asking you separately for each search and each page.")
	return b.String()
}

// ResearchReceipt is the machine-readable half of the run receipt, carried in
// the tool response metadata so the UI can render the total in red without
// parsing prose back out of the report.
type ResearchReceipt struct {
	Helpers        int     `json:"helpers"`
	Sessions       int     `json:"sessions"`
	TokensIn       int64   `json:"tokens_in"`
	TokensOut      int64   `json:"tokens_out"`
	ToolCalls      int64   `json:"tool_calls"`
	Cost           float64 `json:"cost"`
	CostPerMillion float64 `json:"cost_per_million"`
	Ratio          float64 `json:"ratio"`
}

func newResearchReceipt(total helperSpend, helpers, sessions int) ResearchReceipt {
	r := ResearchReceipt{
		Helpers: helpers, Sessions: sessions,
		TokensIn: total.inTokens, TokensOut: total.outTokens,
		ToolCalls: total.toolCalls, Cost: total.cost,
	}
	if tokens := total.inTokens + total.outTokens; tokens > 0 {
		r.CostPerMillion = total.cost / (float64(tokens) / 1e6)
	}
	if total.outTokens > 0 {
		r.Ratio = float64(total.inTokens) / float64(total.outTokens)
	}
	return r
}

// writeResearchReceipt prints the bill.
//
// Written into the tool's TEXT, not only the metadata, so the model reading its
// own result sees what the fan-out cost. A cost the user can see and the model
// cannot is half a transparency feature.
//
// The ratio is included because it is the number that explains the rest: an
// agent loop re-sends its whole context every turn, so tokens IN dwarf tokens
// OUT, and a reader who sees only the total has no way to know that most of it
// was re-reading rather than thinking.
func writeResearchReceipt(out *strings.Builder, total helperSpend, helpers, sessions int) {
	r := newResearchReceipt(total, helpers, sessions)

	// A FENCED BLOCK, NOT A MARKDOWN TABLE.
	//
	// GORILLA FIX (2026-08-23): the first version used a markdown table. The
	// renderer turned it into a full-width bordered box with an empty first
	// column and a rule stretching the whole terminal, which is the decoration
	// this project has repeatedly been told not to draw. Photographed on the
	// owner's screen: a 140-column horizontal rule above two misaligned cells.
	//
	// A fenced block is monospaced and preserved exactly, so the alignment here
	// is the alignment on screen, at any width, with no rules drawn at all.
	rows := [][2]string{
		{"helpers", fmt.Sprintf("%d  (%d sessions incl. supervisors)", r.Helpers, r.Sessions)},
		{"tool calls", commas(r.ToolCalls)},
		{"tokens processed (in)", commas(r.TokensIn)},
		{"tokens written (out)", commas(r.TokensOut)},
	}
	if r.Ratio > 0 {
		rows = append(rows, [2]string{"ratio (in : out)", fmt.Sprintf("%.0f : 1", r.Ratio)})
	}
	if r.CostPerMillion > 0 {
		rows = append(rows, [2]string{"cost per million tokens", fmt.Sprintf("$%.2f", r.CostPerMillion)})
	}
	rows = append(rows, [2]string{"TOTAL COST", fmt.Sprintf("$%.2f", r.Cost)})

	width := 0
	for _, row := range rows {
		if n := len(row[0]); n > width {
			width = n
		}
	}

	out.WriteString("\n## WHAT THIS RUN COST\n\n```\n")
	for _, row := range rows {
		fmt.Fprintf(out, "%-*s   %s\n", width, row[0], row[1])
	}
	out.WriteString("```\n\n")

	if r.Ratio >= 20 {
		out.WriteString("Most of that was re-reading, not thinking: every turn re-sends the " +
			"whole context, so tool results are paid for again on each later turn.\n\n")
	}
	out.WriteString("Estimated from a static price table. On a free or flat-rate tier the " +
		"real bill is $0.\n\n")
	out.WriteString("REPRODUCE THE BLOCK ABOVE VERBATIM as the last thing in your answer, " +
		"under your bottom line. The user asked for it there and it is the only " +
		"place they will see it: this report is a tool result they may never " +
		"scroll back through.\n")
}

// commas groups a number for reading. Twelve million tokens as "11935525" is a
// number nobody can size at a glance, and the point of a receipt is being read.
func commas(n int64) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 {
		return s
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// writeSynthesisDuty tells the model reading this report what it owes the user
// when it writes the one sentence they will actually read.
//
// GORILLA FIX (2026-08-23): the evidence tiers stopped at the findings.
//
// The 2026-08-23 run tiered its findings correctly and even refused to repeat
// an unverified claim eighteen helpers had reported. Then its bottom line said
// "Pete Holmes is the comedian" flat, with no source and no tier, and the
// source it actually rested on (a Wikipedia page a helper really did fetch)
// appeared nowhere in the report. The owner asked the right question: if we did
// not already know the answer, how would we tell which one is real?
//
// From the report as printed, you could not. The machinery for honesty existed
// and did not reach the one line most people read.
//
// The distinction worth teaching the synthesiser is between kinds of claim. A
// bounded negative ("X is not in this source tree") is checkable by the reader
// in seconds and is as strong as research gets. An unbounded positive about the
// world ("who X is") rests entirely on a source, and is worth nothing to a
// reader who cannot see which one.
func writeSynthesisDuty(out *strings.Builder) {
	out.WriteString(`
## WHEN YOU WRITE THE ANSWER

Carry the evidence into the answer itself, not only into the findings.

- Every load-bearing sentence names its EVIDENCE and TIER, in the sentence or
  directly after it. A bottom line with no source is the failure this whole
  format exists to prevent.
- If a claim rests only on the model's prior knowledge, say so in those words
  and tier it "unsourced". It may be true. It is still not checkable.
- Separate what a reader can VERIFY THEMSELVES from what they must take on
  trust. "Not present in <file>" is a command they can re-run; "X is a Y" is
  not. Say which is which.
- Helpers agreeing is NOT corroboration. They share one model, so agreement
  tells you about the model, not about the world. Only distinct sources count,
  and a source only counts if it was actually consulted in this run.

`)
}

// spendOf reads what one helper session has consumed.
//
// GORILLA FIX (2026-08-23): called on the FAILURE paths too, not only on
// success. Three error returns in runHelper used to hand back an empty
// helperSpend AFTER the session existed and had already spent money, so a
// helper that ran and then failed reported zero.
//
// That is not an edge case, it is the common case on a free tier. Measured on
// the 2026-08-23 22:28 run: 20 errors, a receipt reading $3.54, and $10.42
// actually spent across the helper sessions. Two thirds of the bill invisible,
// in the very receipt built that afternoon to make the bill visible.
//
// Same family as the cancelled-run rollup fixed earlier the same day: money is
// spent on the way to a failure, and an error path that returns a zeroed
// accounting struct is the same thing as not writing the ledger at all.
//
// The CUMULATIVE fields, because PromptTokens is current context occupancy:
// see A_Gauge_Is_Not_A_Total. A retry storm is exactly where the two diverge
// most, since every retry re-sends the whole context.
func (r *researchTool) spendOf(ctx context.Context, helperSessionID string) helperSpend {
	updated, err := r.sessions.Get(ctx, helperSessionID)
	if err != nil {
		return helperSpend{}
	}
	spent := helperSpend{
		cost:      updated.Cost,
		inTokens:  updated.CumulativePromptTokens,
		outTokens: updated.CumulativeCompletionTokens,
	}
	if msgs, err := r.messages.List(ctx, helperSessionID); err == nil {
		for _, m := range msgs {
			spent.toolCalls += int64(len(m.ToolCalls()))
		}
	}
	return spent
}
