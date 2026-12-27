//go:build integration

// Copyright 2026. Licensed under the Apache License, Version 2.0.

package zabbixsync

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/util/uuid"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

type countingCaller struct {
	Caller
	writes int
}

func (c *countingCaller) Call(ctx context.Context, method string, params, out any) error {
	if !strings.HasSuffix(method, ".get") {
		c.writes++
	}
	return c.Caller.Call(ctx, method, params, out)
}

func TestGroupAPIIntegration(t *testing.T) {
	url, token := os.Getenv("ZABBIX_TEST_URL"), os.Getenv("ZABBIX_TEST_TOKEN")
	if url == "" || token == "" {
		t.Skip("set ZABBIX_TEST_URL and ZABBIX_TEST_TOKEN for an isolated Zabbix test instance")
	}
	api, err := NewCaller(url, token)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []Kind{HostGroups, TemplateGroups} {
		t.Run(kind.Method, func(t *testing.T) {
			ctx := t.Context()
			caller := &countingCaller{Caller: api}
			h := &groupHandler[*zabbixv1.ZabbixHostGroup]{api: NewAPI(caller, kind), description: kind.Description}
			group := testGroup()
			group.Spec.UUID = strings.ReplaceAll(string(uuid.NewUUID()), "-", "")
			group.Spec.Name = fmt.Sprintf("operator-it-%s", group.Spec.UUID)
			target, err := h.Ensure(ctx, group, zabbixv1.ZabbixGroupTargetStatus{})
			if target.GroupID != "" {
				t.Cleanup(func() {
					if err := h.Delete(context.Background(), group, target); err != nil {
						t.Errorf("cleaning up %s: %v", group.Spec.Name, err)
					}
				})
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.Ensure(ctx, group, target); err != nil || caller.writes != 1 {
				t.Fatalf("unchanged sync: writes=%d err=%v", caller.writes, err)
			}
			group.Spec.Name += "-updated"
			if _, err := h.Ensure(ctx, group, target); err != nil {
				t.Fatal(err)
			}
			if err := h.api.Rename(ctx, target.GroupID, group.Spec.Name+"-manual"); err != nil {
				t.Fatal(err)
			}
			if _, err := h.Ensure(ctx, group, target); err != nil {
				t.Fatal(err)
			}
			got, err := h.api.Get(ctx, target.GroupID)
			if err != nil || got == nil || got.Name != group.Spec.Name || caller.writes != 4 {
				t.Fatalf("drift repair: group=%+v writes=%d err=%v", got, caller.writes, err)
			}
		})
	}
}
