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

package zabbixmacro

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"unicode/utf8"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Zabbix values of the macro type property.
const (
	TypeText   = "0"
	TypeSecret = "1"
	TypeVault  = "2"
)

// Properties of user macros in the Zabbix API.
const (
	FieldMacro       = "macro"
	FieldType        = "type"
	FieldValue       = "value"
	FieldDescription = "description"
)

// MaxValueLength is the maximum number of characters of a macro value.
const MaxValueLength = 2048

var typeValues = map[zabbixv1.ZabbixMacroType]string{
	zabbixv1.ZabbixMacroText:   TypeText,
	zabbixv1.ZabbixMacroSecret: TypeSecret,
	zabbixv1.ZabbixMacroVault:  TypeVault,
}

// TypeValue returns the Zabbix value of a macro type; an empty type is Text.
func TypeValue(macroType zabbixv1.ZabbixMacroType) string {
	if value, ok := typeValues[macroType]; ok {
		return value
	}
	return TypeText
}

// Observed is a user macro read from Zabbix. Zabbix does not return the values of secret macros.
type Observed struct {
	Macro       string `json:"macro"`
	Type        string `json:"type"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// Desired is a user macro whose value has been resolved, ready to be compared and written.
type Desired struct {
	// Name is the parsed macro.
	Name Name
	// Macro is the macro as written in the spec.
	Macro       string
	Type        string
	Value       string
	Description string
	// Checksum identifies the value of a secret macro, see Checksum. Empty for other types.
	Checksum string
}

// Resolve reads the value of a macro and returns the desired macro. Values read from Secrets in
// namespace are used as-is. checksumKey keys the checksum of secret values, see Checksum.
// Missing Secrets and invalid values are reported as zabbixsync.DependencyError; errors never
// include the value.
func Resolve(
	ctx context.Context, reader client.Reader, namespace, checksumKey string, macro *zabbixv1.ZabbixMacro,
) (*Desired, error) {
	name, err := Parse(macro.Macro)
	if err != nil {
		return nil, zabbixsync.NewDependencyError("%w", err)
	}
	desired := &Desired{
		Name:        name,
		Macro:       macro.Macro,
		Type:        TypeValue(macro.Type),
		Value:       macro.Value,
		Description: macro.Description,
	}
	if source := macro.ValueFrom; source != nil {
		value, err := zabbixsync.ReadSecretValue(ctx, reader, namespace, source.SecretKeyRef)
		if err != nil {
			return nil, err
		}
		if !utf8.ValidString(value) || utf8.RuneCountInString(value) > MaxValueLength {
			return nil, zabbixsync.NewDependencyError(
				"value of macro %s in Secret %s/%s key %q must be valid UTF-8 with at most %d characters",
				macro.Macro, namespace, source.SecretKeyRef.Name, source.SecretKeyRef.Key, MaxValueLength)
		}
		desired.Value = value
	}
	if desired.Type == TypeSecret {
		desired.Checksum = Checksum(checksumKey, desired.Value)
	}
	return desired, nil
}

// Checksum identifies a secret value without revealing it. It is an HMAC-SHA256 keyed with key,
// e.g. the API token of the operator, so that low-entropy values cannot be guessed from the
// checksum without the key.
func Checksum(key, value string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

// Matches reports whether the observed macro is the desired macro, comparing the keys of the macros.
func (d *Desired) Matches(observedMacro string) bool {
	name, err := Parse(observedMacro)
	return err == nil && name.Key() == d.Name.Key()
}

// ChangedFields lists the properties of the observed macro that differ from the desired macro.
// Equivalent forms of the macro name are not a change. Zabbix does not return the values of
// secret macros, so their value is changed when it is not secret in Zabbix or the checksum differs
// from lastChecksum, the checksum of the value last written.
func (d *Desired) ChangedFields(observed Observed, lastChecksum string) []string {
	var changed []string
	if !d.Matches(observed.Macro) {
		changed = append(changed, FieldMacro)
	}
	if observed.Type != d.Type {
		changed = append(changed, FieldType)
	}
	if d.Type == TypeSecret {
		if observed.Type != TypeSecret || d.Checksum != lastChecksum {
			changed = append(changed, FieldValue)
		}
	} else if observed.Value != d.Value {
		changed = append(changed, FieldValue)
	}
	if observed.Description != d.Description {
		changed = append(changed, FieldDescription)
	}
	return changed
}

// Params returns all writable properties of the macro. They are written together, because Zabbix
// clears or keeps the value when the type changes and the value is omitted.
func (d *Desired) Params() map[string]any {
	return map[string]any{
		FieldMacro:       d.Macro,
		FieldType:        d.Type,
		FieldValue:       d.Value,
		FieldDescription: d.Description,
	}
}
