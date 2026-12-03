package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/nickstrad/mansio/server/internal/actor"
	"github.com/nickstrad/mansio/server/internal/errs"
	"github.com/nickstrad/mansio/server/internal/front"
	"github.com/nickstrad/mansio/server/internal/load"
	"github.com/nickstrad/mansio/server/internal/ticket"
	"github.com/nickstrad/mansio/server/internal/tlsx"
)

// Config is agentd's JSON config. Defaults are applied before decoding (a file overrides them); unknown fields
// are errors. Relative paths are relative to the config file's directory.
type Config struct {
	Listen       string   `json:"listen"`        // query listener; default 127.0.0.1:7070 (":0" picks a port)
	HealthListen string   `json:"health_listen"` // optional lifecycle listener: /healthz, /livez, /readyz, /metrics
	Protocols    []string `json:"protocols"`     // "h1", "h2c"; default both (plain HTTP only)
	// TLS makes the query listener speak HTTPS (tls.go); required for a non-loopback listen without -dev.
	TLS *TLSFiles `json:"tls"`
	VM  string    `json:"vm"` // this VM's id: the ticket audience (required)

	// AdminListen is the optional admin listener (runtime controls, admin.go): a loopback address only, since
	// binding is its only access control.
	AdminListen string `json:"admin_listen"`

	// Serve the <db>.db files in db_dir at default_epoch (or epochs[db]).
	DBDir string   `json:"db_dir"` // directory of <db>.db files (required)
	DBs   []string `json:"dbs"`    // serve only these; default every *.db in db_dir
	// CreateDBs creates a database not found at start (an empty <db>.db) on its first request admitted at
	// default_epoch; db_dir may then start empty (create.go).
	CreateDBs bool `json:"create_dbs"`
	// The creation caps (create_dbs): databases on this agent and per tenant, counting those found at start;
	// default 10 000 and 100. Past one a request is QuotaExceeded (429).
	MaxDBs          int `json:"max_dbs"`
	MaxDBsPerTenant int `json:"max_dbs_per_tenant"`
	// KeysFile contains the ticket issuer's public keys.
	KeysFile string `json:"keys_file"`
	// SchemasDir contains <app>/<name>.json files in fingerprint form, loaded at startup.
	SchemasDir   string        `json:"schemas_dir"`
	SchemaCache  int           `json:"schema_cache"`
	ClockSkew    load.Duration `json:"clock_skew"`
	MaxTicketTTL load.Duration `json:"max_ticket_ttl"`
	TicketCache  int           `json:"ticket_cache"` // verified tickets remembered; 0 = off

	// A ticket uses default_epoch unless the database has an entry in epochs.
	DefaultEpoch uint64            `json:"default_epoch"`
	Epochs       map[string]uint64 `json:"epochs"`

	Admission         front.AdmissionLimits `json:"admission"`
	Limits            front.Limits          `json:"limits"`
	DefaultTimeout    load.Duration         `json:"default_timeout"`
	MaxTimeout        load.Duration         `json:"max_timeout"`
	StatementTimeout  load.Duration         `json:"statement_timeout"`
	ReplyGrace        load.Duration         `json:"reply_grace"`
	DrainTimeout      load.Duration         `json:"drain_timeout"`   // front drain, the first part of shutdown_budget
	ShutdownBudget    load.Duration         `json:"shutdown_budget"` // whole shutdown: drain, close databases; default 60 s
	ReadHeaderTimeout load.Duration         `json:"read_header_timeout"`
	BodyReadTimeout   load.Duration         `json:"body_read_timeout"` // whole request body; default 5 s
	IdleTimeout       load.Duration         `json:"idle_timeout"`
	Actor             load.ActorConfig      `json:"actor"`
	// actorQueues counts every actor's refusals and mailbox waits (set by newAgent; nil counts nothing).
	actorQueues *actor.Queues

	// Startup and readiness. Databases open in the background, startup_workers at a time,
	// while the agent already serves. /readyz reflects a probe every ready_interval, each bounded by
	// ready_timeout (which must be shorter).
	StartupWorkers int           `json:"startup_workers"` // default 16
	ReadyInterval  load.Duration `json:"ready_interval"`  // default 1 s
	ReadyTimeout   load.Duration `json:"ready_timeout"`   // default 500 ms

	// EventLog writes mansio's event log (events.go, internal/eventlog) for the offline TS ingest and analysis
	// catalog; nil = none.
	EventLog *EventLogConfig `json:"event_log"`

	LogFile  string `json:"log_file"`  // JSON log; default stderr
	LogLevel string `json:"log_level"` // debug | info (default) | warn; POST /admin/loglevel changes it at run time

	// Dev allows a plain HTTP listener off loopback.
	Dev bool `json:"-"`
}

// EventLogConfig is the request log: JSON lines under <dir>/server/<YYYY-MM-DD>/events-<HH>-<pid>-<seq>.jsonl
// (docs/observability.md).
type EventLogConfig struct {
	Dir          string `json:"dir"`            // required
	Level        string `json:"level"`          // debug | info (default) | warn | error
	TraceSQL     bool   `json:"trace_sql"`      // a sql record per statement; failed statements always
	Buffer       int    `json:"buffer"`         // queued records before drops; default 8192
	MaxFileBytes int64  `json:"max_file_bytes"` // roll size; default 64 MiB
	// MaxTotalBytes and MaxAge bound the files this agent keeps under <dir>/server: when a new file is opened,
	// the oldest are deleted until the rest total at most max_total_bytes (default 4 GiB) and none is older
	// than max_age (default 45 days = "1080h"). They are the only retention: a log collector is expected to
	// ship files before they reach these limits. A file deleted here before it was shipped is lost telemetry,
	// counted in mansio_eventlog_retired_total. 0 = the default; negative = no limit of that kind.
	MaxTotalBytes int64         `json:"max_total_bytes"`
	MaxAge        load.Duration `json:"max_age"`
}

func (c *Config) actorConfig() actor.Config {
	a := c.Actor.Actor()
	a.Queues = c.actorQueues
	return a
}

func defaults() Config {
	d := func(v time.Duration) load.Duration { return load.Duration{Duration: v} }
	return Config{
		Listen: "127.0.0.1:7070", Protocols: []string{"h1", "h2c"},
		MaxDBs: 10_000, MaxDBsPerTenant: 100,
		ClockSkew: d(5 * time.Second), MaxTicketTTL: d(10 * time.Minute), TicketCache: 65536, DefaultEpoch: 1,
		SchemaCache:    1024,
		Limits:         front.Limits{}.WithDefaults(),
		DefaultTimeout: d(2 * time.Second), MaxTimeout: d(30 * time.Second), StatementTimeout: d(time.Second),
		ReplyGrace: d(time.Second), DrainTimeout: d(10 * time.Second), ShutdownBudget: d(time.Minute), ReadHeaderTimeout: d(5 * time.Second), BodyReadTimeout: d(5 * time.Second),
		IdleTimeout: d(2 * time.Minute), LogLevel: "info",
		StartupWorkers: 16, ReadyInterval: d(time.Second), ReadyTimeout: d(500 * time.Millisecond),
	}
}

// parseConfig decodes r over the defaults and validates, reporting every problem at once. dir resolves
// relative paths.
func parseConfig(r io.Reader, dir string) (*Config, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	c := defaults()
	if err := dec.Decode(&c); err != nil {
		return nil, err
	}
	var problems []error
	bad := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }
	if c.VM == "" {
		bad("vm is required")
	}
	if c.DBDir == "" {
		bad("db_dir is required")
	}
	if c.CreateDBs && c.SchemasDir == "" {
		bad("create_dbs needs schemas_dir: a database is only created for a registered schema")
	}
	if c.MaxDBs < 1 || c.MaxDBsPerTenant < 1 || c.MaxDBsPerTenant > c.MaxDBs {
		bad("max_dbs and max_dbs_per_tenant must be >= 1, max_dbs_per_tenant <= max_dbs")
	}
	if c.KeysFile == "" {
		bad("keys_file is required (the ticket public keys)")
	}
	if c.Listen == "" {
		bad("listen is required")
	}
	if c.TLS != nil && (c.TLS.CertFile == "" || c.TLS.KeyFile == "") {
		bad("tls: cert_file and key_file are both required")
	}
	if c.AdminListen != "" && !tlsx.Loopback(c.AdminListen) {
		bad("admin_listen %q must be a loopback address such as 127.0.0.1:7072 (binding is the admin endpoints' only access control)", c.AdminListen)
	}
	if len(c.Protocols) == 0 {
		bad("protocols: at least one of h1, h2c")
	}
	for _, p := range c.Protocols {
		if p != "h1" && p != "h2c" {
			bad("protocols: %q is not h1 or h2c", p)
		}
	}
	for _, db := range c.DBs {
		if err := front.CheckDBID(db); err != nil {
			bad("dbs: %q: %v", db, err)
		}
	}
	for db, e := range c.Epochs {
		if e == 0 {
			bad("epochs[%s]: epoch 0 means not owned; leave the database out of dbs instead", db)
		}
	}
	if c.DefaultEpoch == 0 {
		bad("default_epoch must be >= 1")
	}
	for name, d := range map[string]time.Duration{"clock_skew": c.ClockSkew.Duration, "max_ticket_ttl": c.MaxTicketTTL.Duration} {
		if d < 0 {
			bad("%s must be >= 0", name)
		}
	}
	for name, d := range map[string]time.Duration{"default_timeout": c.DefaultTimeout.Duration, "max_timeout": c.MaxTimeout.Duration,
		"statement_timeout": c.StatementTimeout.Duration, "reply_grace": c.ReplyGrace.Duration, "drain_timeout": c.DrainTimeout.Duration,
		"shutdown_budget":     c.ShutdownBudget.Duration,
		"read_header_timeout": c.ReadHeaderTimeout.Duration, "body_read_timeout": c.BodyReadTimeout.Duration, "idle_timeout": c.IdleTimeout.Duration} {
		if d <= 0 {
			bad("%s must be > 0", name)
		}
	}
	if c.DefaultTimeout.Duration > c.MaxTimeout.Duration {
		bad("default_timeout %v is over max_timeout %v", c.DefaultTimeout, c.MaxTimeout)
	}
	if c.StartupWorkers < 1 {
		bad("startup_workers must be >= 1")
	}
	if c.ReadyTimeout.Duration >= c.ReadyInterval.Duration {
		bad("ready_timeout %v must be shorter than ready_interval %v", c.ReadyTimeout, c.ReadyInterval)
	}
	if c.DrainTimeout.Duration > c.ShutdownBudget.Duration {
		bad("drain_timeout %v is over shutdown_budget %v (the drain is part of the shutdown)", c.DrainTimeout, c.ShutdownBudget)
	}
	if c.Limits.MaxBody <= 0 || c.Limits.MaxSQL <= 0 || c.Limits.MaxArgs <= 0 || c.Limits.MaxRows <= 0 {
		bad("limits must all be > 0")
	}
	if a := c.Admission; min(a.TenantInFlight, a.TenantQueue, a.DBInFlight, a.DBQueue, a.VMInFlight, a.VMQueue) < 0 {
		bad("admission: caps must be >= 0 (0 = default)")
	}
	c.Admission = c.Admission.WithDefaults() // after decoding: the VM defaults derive from the file's db_in_flight
	if a := c.Admission; a.DBInFlight > a.TenantInFlight || a.TenantInFlight > a.VMInFlight {
		bad("admission: caps must nest: db_in_flight %d <= tenant_in_flight %d <= vm_in_flight %d", a.DBInFlight, a.TenantInFlight, a.VMInFlight)
	}
	if err := c.Actor.Actor().Validate(); err != nil {
		bad("actor: %w", err)
	}
	switch c.LogLevel {
	case "debug", "info", "warn":
	default:
		bad("log_level %q: want debug, info or warn", c.LogLevel)
	}
	paths := []*string{&c.DBDir, &c.KeysFile, &c.LogFile, &c.SchemasDir}
	if e := c.EventLog; e != nil {
		checkEventLog(e, bad)
		paths = append(paths, &e.Dir)
	}
	if c.TLS != nil {
		paths = append(paths, &c.TLS.CertFile, &c.TLS.KeyFile)
	}
	for _, p := range paths {
		if *p != "" && !filepath.IsAbs(*p) {
			*p = filepath.Join(dir, *p)
		}
	}
	return &c, errors.Join(problems...)
}

// loadConfig reads and validates the config file.
func loadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errs.Wrap(module, err, "cannot open config").With("path", path)
	}
	defer f.Close()
	c, err := parseConfig(f, filepath.Dir(path))
	if err != nil {
		return nil, errs.Wrap(module, err, "invalid config %s", path).With("path", path)
	}
	return c, nil
}

// loadKeys reads the ticket public key set.
func loadKeys(path string) (*ticket.KeyRing, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errs.Wrap(module, err, "cannot open keys_file").With("path", path)
	}
	defer f.Close()
	keys, err := ticket.ParsePublicKeys(f)
	if err != nil {
		return nil, errs.Wrap(module, err, "invalid keys_file %s", path).With("path", path)
	}
	return ticket.NewKeyRing(keys), nil
}
