package app

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DawnKosmos/bybit-go5/marketdata/domain"
)

// SnapshotPort is the read port for snapshot-bound operations (A5).
// WHY snapshot-bound: every read names its immutable snapshot; a later
// revision publishes a new manifest and never rewrites the old one (02).
type SnapshotPort interface {
	SnapshotBars(snapshotID, seriesID string, r domain.Range) ([]domain.Bar, error)
	SnapshotSeries(snapshotID string) ([]string, error)
	SnapshotManifestEntries(snapshotID string) ([]string, error)
	SnapshotExists(snapshotID string) bool
	ListingStart(seriesID string) (time.Time, bool)
	RawFields(snapshotID string) ([]FieldInfo, error)
}

// ArtifactStore persists rendered export bytes content-addressed.
type ArtifactStore interface {
	PutBytes(b []byte) (string, error)
}

// ExportPlanStore persists export previews for hash-bound starts.
type ExportPlanStore interface {
	SaveExportPlan(p ExportPlan) error
	GetExportPlan(id string) (ExportPlan, bool, error)
}

type ExportPlan struct {
	ID              string       `json:"planId"`
	ActorID         string       `json:"actorId"`
	Profile         string       `json:"profile"`
	SnapshotIDs     []string     `json:"snapshotIds"`
	Range           domain.Range `json:"range"`
	FieldIDs        []string     `json:"fieldIds"`
	Fingerprint     string       `json:"fingerprint"`
	ContentHash     string       `json:"contentHash"`
	QualityDecision string       `json:"qualityDecision"`
	Rows            int          `json:"rows"`
	PlanHash        string       `json:"planHash"`
}

// --- opaque pagination cursor (03): bound to actor/snapshot/filter ---

type cursorPayload struct {
	Offset int    `json:"o"`
	Hash   string `json:"h"`
}

func encodeCursor(offset int, bindingHash string) string {
	b, _ := json.Marshal(cursorPayload{Offset: offset, Hash: bindingHash})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(s string) (cursorPayload, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursorPayload{}, err
	}
	var c cursorPayload
	if err := json.Unmarshal(b, &c); err != nil {
		return cursorPayload{}, err
	}
	return c, nil
}

func cursorBinding(actorID, snapshotID string, parts ...string) string {
	all := append([]string{actorID, snapshotID}, parts...)
	return PayloadHash("cursor", all...)
}

var _ = fmt.Sprintf
