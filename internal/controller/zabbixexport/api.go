/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package zabbixexport

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Import rule names of configuration.import.
const (
	RuleCreate = "createMissing"
	RuleUpdate = "updateExisting"
	RuleDelete = "deleteMissing"
)

// CreateUpdateDelete is the import rule that creates, updates and deletes entities.
var CreateUpdateDelete = map[string]bool{RuleCreate: true, RuleUpdate: true, RuleDelete: true}

// Import imports a JSON export document with configuration.import.
func Import(ctx context.Context, caller zabbixsync.Caller, rules map[string]any, source []byte) error {
	params := map[string]any{"format": "json", "rules": rules, "source": string(source)}
	var result bool
	if err := caller.Call(ctx, "configuration.import", params, &result); err != nil {
		return err
	}
	if !result {
		return fmt.Errorf("configuration.import returned false")
	}
	return nil
}

// Export returns the JSON export document of the objects selected by options, e.g.
// {"templates": ["10500"]}, with configuration.export.
func Export(ctx context.Context, caller zabbixsync.Caller, options map[string]any) ([]byte, error) {
	var result string
	if err := caller.Call(ctx, "configuration.export", map[string]any{"format": "json", "options": options}, &result); err != nil {
		return nil, err
	}
	return []byte(result), nil
}

// Checksum returns a SHA-256 checksum of an export document that does not depend on the
// formatting of the document or the order of object keys. filter may remove the parts of the
// parsed document that are not managed by the operator before the checksum is computed.
func Checksum(export []byte, filter func(document map[string]any)) (string, error) {
	var document map[string]any
	if err := json.Unmarshal(export, &document); err != nil {
		return "", fmt.Errorf("parse export: %w", err)
	}
	if inner, ok := document["zabbix_export"].(map[string]any); ok {
		// Older Zabbix versions include the export date, which changes with every export.
		delete(inner, "date")
	}
	if filter != nil {
		filter(document)
	}
	canonical, err := json.Marshal(document)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// CanSkipExport applies only after confirming the identity and desired state are unchanged.
func CanSkipExport(ctx context.Context, period *metav1.Duration, target zabbixv1.ZabbixTargetStatus, generation int64) bool {
	if period == nil || period.Duration <= 0 || target.LastDriftCheck.IsZero() ||
		!target.Ready || target.ObservedGeneration != generation || zabbixsync.ForceRequested(ctx) {
		return false
	}
	age := time.Since(target.LastDriftCheck.Time)
	return age >= 0 && age < period.Duration
}

// MarkChecked records a completed full check only when exports are rate limited.
func MarkChecked(period *metav1.Duration, target *zabbixv1.ZabbixTargetStatus) {
	if period != nil && period.Duration > 0 {
		now := metav1.Now()
		target.LastDriftCheck = &now
	}
}

// Drifted reports whether an imported object must be imported again: when it does not exist,
// when the desired document changed since the last import, or when its export changed since the
// last import, e.g. because it was modified in Zabbix. exportChecksum returns the checksum of the
// current export of the object.
func Drifted(
	exists bool, documentChecksum, lastDocumentChecksum, lastExportChecksum string, exportChecksum func() (string, error),
) (bool, error) {
	if !exists || documentChecksum != lastDocumentChecksum || lastExportChecksum == "" {
		return true, nil
	}
	current, err := exportChecksum()
	if err != nil {
		return false, err
	}
	return current != lastExportChecksum, nil
}
