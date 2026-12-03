# Agent shutdown

The agent stops background startup and readiness workers, drains HTTP within `drain_timeout`,
and closes the local actor host within the remaining `shutdown_budget`. The actor host closes
SQLite connections and answers queued work it could not start. The event logger gets a short
separate budget to finish writing buffered records.

The [shutdown tests](../../../cmd/agentd/lifecycle_test.go) cover drain timing and SIGTERM.
