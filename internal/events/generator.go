package events

import (
    "fmt"
    "math/rand"
    "time"
)

var externalIPs = []string{
    "185.220.101.47", "45.33.32.156", "198.51.100.23",
    "203.0.113.99", "91.108.4.1",
}

// logTemplates maps each event type to realistic raw log strings.
// %s placeholders: first = source IP, second = dest IP or username.
var logTemplates = map[EventType][]string{
    EventLoginAnomaly: {
        "Auth failure for user %s from %s — 47 attempts in 120s, account locked",
        "Successful login for %s from new geolocation %s — no prior access from region",
        "MFA bypass attempt for %s from %s — token replay suspected",
    },
    EventPortScan: {
        "Sequential port probe from %s → %s — 1024 ports in 8 seconds",
        "SYN scan from %s across subnet %s — stealth fingerprinting pattern",
    },
    EventLateralMovement: {
        "SMB lateral move: %s authenticated to %s via pass-the-hash",
        "WMI remote exec from %s → %s — cmd.exe spawned under service account",
        "Kerberoasting from %s — SPN enumeration, target %s",
    },
    EventDataExfiltration: {
        "Anomalous outbound: %s → %s — 4.7GB in 12 min via HTTPS",
        "DNS tunneling from %s → %s — high-entropy subdomains",
        "Archive staged on %s, C2 beaconing to %s",
    },
    EventPrivEscalation: {
        "Token impersonation on %s by %s — SeImpersonatePrivilege abuse",
        "UAC bypass via fodhelper.exe on %s, triggered by %s",
    },
    EventC2Beacon: {
        "Beacon to %s from %s — 60s interval, likely Cobalt Strike",
        "HTTPS C2: %s → %s — cert issued 2h ago",
    },
    EventBruteForce: {
        "Credential stuffing %s from %s — 8,400 attempts, 12 valid hits",
        "SSH brute force: %s → %s — root login, 2,100 attempts in 5min",
    },
}

// Generate creates a realistic random SecurityEvent for the given tenant.
func Generate(tenant Tenant) SecurityEvent {
    allTypes := []EventType{
        EventLoginAnomaly, EventPortScan, EventLateralMovement,
        EventDataExfiltration, EventPrivEscalation, EventC2Beacon, EventBruteForce,
    }

    evType := allTypes[rand.Intn(len(allTypes))]
    srcIP := fmt.Sprintf("%s%d", tenant.IPPrefix, rand.Intn(253)+1)
    dstIP := externalIPs[rand.Intn(len(externalIPs))]
    username := tenant.Users[rand.Intn(len(tenant.Users))]

    templates := logTemplates[evType]
    rawLog := fmt.Sprintf(
        templates[rand.Intn(len(templates))],
        username, srcIP, // note: some templates use user first, some IP first
    )

    return SecurityEvent{
        ID:         fmt.Sprintf("EVT-%s-%d", tenant.ID[:5], time.Now().UnixNano()%99999),
        TenantID:   tenant.ID,
        TenantName: tenant.Name,
        Type:       evType,
        SourceIP:   srcIP,
        DestIP:     dstIP,
        Timestamp:  time.Now(),
        Details: map[string]string{
            "username": username,
            "industry": tenant.Industry,
            "size":     tenant.Size,
        },
        RawLog: rawLog,
    }
}
