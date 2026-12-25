package storage

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/DawnKosmos/bybit-go5/marketdata/app"
	"github.com/DawnKosmos/bybit-go5/marketdata/domain"
)

// SnapshotBars reads the bars of the latest manifest for snapshotID,
// filtered by series and half-open range. Snapshots are immutable: a
// later revision publishes a NEW manifest and never rewrites this one
// (02: alter Snapshot bleibt). Latest = most recently published manifest
// carrying that snapshot_id.

func (s *Store) latestManifest(snapshotID string) (manifestID string, entries []string, err error) {
	err = s.DB.QueryRow(`SELECT manifest_id FROM manifests WHERE snapshot_id=? ORDER BY created_at DESC, manifest_id DESC LIMIT 1`, snapshotID).Scan(&manifestID)
	if err == sql.ErrNoRows {
		return "", nil, fmt.Errorf("snapshot not found: %s", snapshotID)
	}
	if err != nil {
		return "", nil, err
	}
	rows, err := s.DB.Query(`SELECT hash FROM manifest_entries WHERE manifest_id=? ORDER BY position`, manifestID)
	if err != nil {
		return "", nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return "", nil, err
		}
		entries = append(entries, h)
	}
	return manifestID, entries, rows.Err()
}

func (s *Store) SnapshotExists(snapshotID string) bool {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM manifests WHERE snapshot_id=?`, snapshotID).Scan(&n)
	return n > 0
}

// SnapshotSeries lists the series that have bar objects in the snapshot.
func (s *Store) SnapshotSeries(snapshotID string) ([]string, error) {
	_, entries, err := s.latestManifest(snapshotID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, h := range entries {
		var owner string
		if qerr := s.DB.QueryRow(`SELECT series_id FROM bar_objects WHERE hash=?`, h).Scan(&owner); qerr == nil && !seen[owner] {
			seen[owner] = true
			out = append(out, owner)
		}
	}
	sort.Strings(out)
	return out, nil
}

// SnapshotManifestEntries returns the immutable entry hashes (parents for
// fingerprints/lineage).
func (s *Store) SnapshotManifestEntries(snapshotID string) ([]string, error) {
	_, entries, err := s.latestManifest(snapshotID)
	return entries, err
}

func (s *Store) SnapshotBars(snapshotID, seriesID string, r domain.Range) ([]domain.Bar, error) {
	_, entries, err := s.latestManifest(snapshotID)
	if err != nil {
		return nil, err
	}
	var out []domain.Bar
	for _, h := range entries {
		var owner string
		qerr := s.DB.QueryRow(`SELECT series_id FROM bar_objects WHERE hash=?`, h).Scan(&owner)
		if qerr != nil || owner != seriesID {
			continue // raw entry or other series: not part of this read
		}
		data, err := os.ReadFile(s.CASPath(h))
		if err != nil {
			return nil, err
		}
		bars, err := ReadBarsParquet(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, b := range bars {
			if !b.OpenTime.Before(r.Start) && b.OpenTime.Before(r.End) {
				out = append(out, b)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OpenTime.Before(out[j].OpenTime) })
	return out, nil
}

// RawFields derives the observed field catalog from the snapshot's raw
// payloads (02 F8): JSON-pointer paths with ~0/~1 escaping, array index
// segments collapsed to the schema position 0 with an explicit index
// marker, observed type variants per path. Reindexing old raw objects
// is a pure offline re-read — no provider contact.
func (s *Store) RawFields(snapshotID string) ([]app.FieldInfo, error) {
	_, entries, err := s.latestManifest(snapshotID)
	if err != nil {
		return nil, err
	}
	types := map[string]map[string]bool{}
	for _, h := range entries {
		var owner string
		if qerr := s.DB.QueryRow(`SELECT series_id FROM bar_objects WHERE hash=?`, h).Scan(&owner); qerr == nil {
			continue // parquet entry, not raw payload
		}
		data, err := os.ReadFile(s.CASPath(h))
		if err != nil {
			return nil, err
		}
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			continue // undecodable raw stays quarantined upstream; not a field source
		}
		walkFields(v, "", types, 0)
	}
	paths := make([]string, 0, len(types))
	for p := range types {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	out := make([]app.FieldInfo, 0, len(paths))
	for _, p := range paths {
		ts := make([]string, 0, len(types[p]))
		for t := range types[p] {
			ts = append(ts, t)
		}
		sort.Strings(ts)
		out = append(out, app.FieldInfo{
			FieldID: "observed/bars/v1" + p,
			Path:    p,
			Types:   ts,
			Status:  "observed",
		})
	}
	return out, nil
}

func escapeSeg(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	s = strings.ReplaceAll(s, "/", "~1")
	return s
}

func walkFields(v any, path string, types map[string]map[string]bool, depth int) {
	if depth > 8 {
		return
	}
	kind := jsonKind(v)
	if path != "" {
		if types[path] == nil {
			types[path] = map[string]bool{}
		}
		types[path][kind] = true
	}
	switch t := v.(type) {
	case map[string]any:
		for k, sub := range t {
			walkFields(sub, path+"/"+escapeSeg(k), types, depth+1)
		}
	case []any:
		for _, sub := range t {
			// Array positions are schema segments: index 0 representative,
			// typed by the [*] marker so object key "0" != index 0 (02 F8).
			walkFields(sub, path+"/[*]", types, depth+1)
		}
	}
}

func jsonKind(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}

var _ = time.Now
