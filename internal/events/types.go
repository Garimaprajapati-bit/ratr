package events

import "time"

// EventType is the category of security alert.
// Using a named string type (not plain string) so the compiler
// catches mistakes like passing "login_anomaly" instead of EventLoginAnomaly.
type EventType string

const (
    EventLoginAnomaly     EventType = "LOGIN_ANOMALY"
    EventPortScan         EventType = "PORT_SCAN"
    EventLateralMovement  EventType = "LATERAL_MOVEMENT"
    EventDataExfiltration EventType = "DATA_EXFILTRATION"
    EventPrivEscalation   EventType = "PRIV_ESCALATION"
    EventC2Beacon         EventType = "C2_BEACON"
    EventBruteForce       EventType = "BRUTE_FORCE"
)

// Severity is the triage outcome level.
type Severity string

const (
    SeverityCritical Severity = "CRITICAL"
    SeverityHigh     Severity = "HIGH"
    SeverityMedium   Severity = "MEDIUM"
    SeverityLow      Severity = "LOW"
)

// SecurityEvent is raw telemetry from a tenant endpoint.
// This struct is what flows into the pipeline.
type SecurityEvent struct {
    ID         string
    TenantID   string
    TenantName string
    Type       EventType
    SourceIP   string
    DestIP     string
    Timestamp  time.Time
    Details    map[string]string // username, industry, size, etc.
    RawLog     string
}

// TriageResult is the LLM's structured output for one event.
type TriageResult struct {
    EventID        string
    TenantID       string
    Severity       Severity
    Confidence     float64 // 0.0 to 1.0
    ReasoningTrace string  // ← this is what gets anonymized
    Action         string
    ProcessedAt    time.Time
}

// AnonymizedTrace is a reasoning trace stripped of all tenant-identifying info.
// Safe to store in global cross-tenant memory.
type AnonymizedTrace struct {
    ID             string
    OriginalEvent  EventType
    Severity       Severity
    AnonymizedText string
    Removals       []Removal // audit trail — proof of what was stripped
    CreatedAt      time.Time
}

// Removal is one PII item that was stripped from a reasoning trace.
// Displayed in the CLI as the "isolation proof".
type Removal struct {
    Original    string // what was there: "jsmith"
    Replacement string // what replaced it: "[USER_HASH]"
    Category    string // IP | USERNAME | TENANT | HOSTNAME | EMAIL
}

// SimilarCase is a past trace retrieved from memory to inform current triage.
type SimilarCase struct {
    Trace      AnonymizedTrace
    Similarity float64
    Source     string // "TENANT_MEMORY" or "GLOBAL_MEMORY"
}

// Tenant represents one customer organization.
type Tenant struct {
    ID       string
    Name     string
    Industry string
    Size     string
    IPPrefix string
    Users    []string
}

// AllTenants is the fixed set of mock organizations for the demo.
var AllTenants = []Tenant{
    {
        ID: "tenant-alpha", Name: "Meridian Financial",
        Industry: "Finance", Size: "Enterprise",
        IPPrefix: "10.10.1.",
        Users:    []string{"jsmith", "adavis", "mwilson", "svc_payments", "kroberts"},
    },
    {
        ID: "tenant-beta", Name: "NovaMed Healthcare",
        Industry: "Healthcare", Size: "Mid-Market",
        IPPrefix: "172.16.5.",
        Users:    []string{"drpatel", "nnurse01", "radmin", "svc_hl7", "jdoe_lab"},
    },
    {
        ID: "tenant-gamma", Name: "Axiom Logistics",
        Industry: "Logistics", Size: "SMB",
        IPPrefix: "192.168.1.",
        Users:    []string{"driver01", "warehouse_mgr", "svc_erp", "cfo_axiom"},
    },
}
