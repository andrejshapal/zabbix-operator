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

// Package zabbixmacro implements the user macro logic shared by global macros and the macros of
// hosts, host prototypes and templates: macro name parsing, value resolution and comparison of
// the desired and observed macros.
package zabbixmacro

import (
	"fmt"
	"regexp"
	"strings"
)

// regexPrefix starts a regular expression context, e.g. {$MACRO:regex:"^/var"}.
const regexPrefix = "regex:"

var regexPrefixPattern = regexp.MustCompile(`^\s*` + regexPrefix)

// Name is a parsed user macro.
type Name struct {
	// Macro is the macro name without braces, dollar sign and context, e.g. LOW_SPACE_LIMIT.
	Macro string
	// Context is the unquoted context, or the regular expression if Regex is true.
	Context string
	// HasContext reports whether the macro has a context.
	HasContext bool
	// Regex reports whether the context is a regular expression.
	Regex bool
}

// Key identifies the macro the way Zabbix enforces uniqueness: equivalent forms, e.g. quoted and
// unquoted contexts, have the same key.
func (n Name) Key() string {
	switch {
	case !n.HasContext:
		return n.Macro
	case n.Regex:
		return n.Macro + ":regex:" + n.Context
	default:
		return n.Macro + ":context:" + n.Context
	}
}

// Key parses a user macro and returns its key, see Name.Key.
func Key(macro string) (string, error) {
	name, err := Parse(macro)
	if err != nil {
		return "", err
	}
	return name.Key(), nil
}

// Parser states, as in the Zabbix user macro parser.
const (
	stateNew = iota
	stateEnd
	stateUnquoted
	stateQuoted
	stateEndOfMacro
)

// Parse parses a user macro with an optional context or regular expression, following the
// CUserMacroParser of the Zabbix frontend. The whole string must be a single macro.
func Parse(source string) (Name, error) {
	invalid := func(pos int) (Name, error) {
		return Name{}, fmt.Errorf("invalid user macro %q: incorrect syntax near position %d", source, pos)
	}
	if !strings.HasPrefix(source, "{$") {
		return invalid(0)
	}
	p := 2
	for p < len(source) && isMacroChar(source[p]) {
		p++
	}
	if p == 2 || p == len(source) {
		return invalid(p)
	}
	name := Name{Macro: source[2:p]}
	if source[p] == '}' {
		if p+1 != len(source) {
			return invalid(p + 1)
		}
		return name, nil
	}
	if source[p] != ':' {
		return invalid(p)
	}
	p++
	if regexPrefixPattern.MatchString(source[p:]) {
		name.Regex = true
		p += strings.Index(source[p:], regexPrefix) + len(regexPrefix)
	}

	var context []byte
	quoted := false
	state := stateNew
loop:
	for ; p < len(source); p++ {
		c := source[p]
		switch state {
		case stateNew:
			switch c {
			case ' ':
			case '}':
				state = stateEndOfMacro
			case '"':
				context = append(context, c)
				quoted = true
				state = stateQuoted
			default:
				context = append(context, c)
				state = stateUnquoted
			}
		case stateQuoted:
			context = append(context, c)
			if c == '"' && source[p-1] != '\\' {
				state = stateEnd
			}
		case stateUnquoted:
			if c == '}' {
				state = stateEndOfMacro
			} else {
				context = append(context, c)
			}
		case stateEnd:
			switch c {
			case ' ':
			case '}':
				state = stateEndOfMacro
			default:
				break loop
			}
		case stateEndOfMacro:
			break loop
		}
	}
	if state != stateEndOfMacro || p != len(source) {
		return invalid(p)
	}
	name.HasContext = true
	name.Context = string(context)
	if quoted {
		name.Context = unquote(name.Context)
	}
	return name, nil
}

func isMacroChar(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_'
}

// unquote removes the quotes of a quoted context and the backslashes escaping quotes.
func unquote(context string) string {
	var unquoted strings.Builder
	for p := 1; p < len(context); p++ {
		if context[p] == '\\' && p+1 < len(context) && context[p+1] == '"' {
			continue
		}
		unquoted.WriteByte(context[p])
	}
	s := unquoted.String()
	return s[:len(s)-1]
}
