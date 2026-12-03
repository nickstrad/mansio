package front

// The caller contract: for every answer a client can get from agentd, what a client
// library does by itself. It is written once, here: Contract's rows are generated into docs/retry-contract.md and
// ir/vectors/retry.json (contract_test.go), which the TypeScript SDK tests use.

// ClientAction is what a client library does after an answer, without asking its caller.
type ClientAction string

const (
	ActDone    ClientAction = "done"    // return the answer
	ActRetry   ClientAction = "retry"   // the same route again, after max(Retry-After, jittered backoff)
	ActReroute ClientAction = "reroute" // reconnect or get a new ticket
	ActFail    ClientAction = "fail"    // final: report it to the caller
)

// How a step is charged to the client's retry budget.
const (
	BudgetNone       = ""            // not charged
	BudgetEvery      = "every"       // each one takes a token
	BudgetAfterFirst = "after_first" // a reroute after the call's first takes a token (the first is free)
)

// ContractRow is one answer and the client's part of the contract for it.
type ContractRow struct {
	From       string       `json:"from"`       // who answered: "agent" (POST /v1/query, /v1/ops)
	Code       string       `json:"code"`       // the wire code; "transport" = no answer at all
	Status     int          `json:"status"`     // HTTP status; 0 for no answer
	RetryAfter bool         `json:"retryAfter"` // the answer carries Retry-After (the client waits at least that long)
	Action     ClientAction `json:"action"`
	Budget     string       `json:"budget"` // BudgetNone, BudgetEvery or BudgetAfterFirst
	// MayHaveApplied: a mutation that ends with this answer may have committed (the caller is told so and can
	// retry with the same request id).
	MayHaveApplied bool   `json:"mayHaveApplied"`
	Meaning        string `json:"meaning"`
}

// ContractPolicy are the SDK's numbers by default.
type ContractPolicy struct {
	MaxAttempts     int     `json:"maxAttempts"`     // attempts of one request on one route, the first included
	MaxReroutes     int     `json:"maxReroutes"`     // reroutes of one call
	BackoffBaseMS   int     `json:"backoffBaseMs"`   // first backoff ceiling; doubles per attempt, full jitter
	BackoffMaxMS    int     `json:"backoffMaxMs"`    // cap on a jittered backoff (a server hint may exceed it)
	MaxRetryAfterMS int     `json:"maxRetryAfterMs"` // longest Retry-After honored (MaxRetryAfter)
	BudgetRatio     float64 `json:"budgetRatio"`     // retry tokens earned per first attempt
	BudgetBurst     int     `json:"budgetBurst"`     // most tokens banked
}

// DefaultContractPolicy is what the SDK's defaults must equal (their vector tests check).
var DefaultContractPolicy = ContractPolicy{MaxAttempts: 3, MaxReroutes: 5, BackoffBaseMS: 50, BackoffMaxMS: 5000,
	MaxRetryAfterMS: int(MaxRetryAfter.Milliseconds()), BudgetRatio: 0.1, BudgetBurst: 10}

// Contract is the whole caller contract: the agent's answers from Spec (in Codes order), an attempt that got
// no answer.
func Contract() []ContractRow {
	rows := make([]ContractRow, 0, len(Codes)+1)
	for _, c := range Codes {
		w := Spec[c]
		row := ContractRow{From: "agent", Code: string(c), Status: w.Status, RetryAfter: w.RetryAfter > 0, Action: w.Action, Meaning: w.Retry,
			MayHaveApplied: c == Expired || c == Internal}
		switch w.Action {
		case ActRetry:
			row.Budget = BudgetEvery
		case ActReroute:
			row.Budget = BudgetAfterFirst
		}
		rows = append(rows, row)
	}
	rows = append(rows, ContractRow{"agent", "transport", 0, false, ActReroute, BudgetAfterFirst, true,
		"no answer (connect failure, reset, unreadable body): the server may be unreachable; a write may have committed, so it is retried with the same request id"})
	return rows
}
