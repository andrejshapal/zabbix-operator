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

package zabbixmediatype

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testSecret   = "smtp"
	testPassword = "s3cr3t-password"
	keyPassword  = "password"
	testServer   = "mail.example.com"
)

func emailMediaType() *zabbixv1.ZabbixMediaType {
	return &zabbixv1.ZabbixMediaType{
		ObjectMeta: fz.ObjectMeta(mediaTypeFinalizer),
		Spec: zabbixv1.ZabbixMediaTypeSpec{
			ZabbixSyncSpec:     fz.SyncSpec(),
			Name:               "Email",
			Type:               zabbixv1.ZabbixMediaTypeEmail,
			SMTPServer:         testServer,
			SMTPEmail:          "zabbix@example.com",
			SMTPHelo:           "example.com",
			SMTPSecurity:       "STARTTLS",
			SMTPVerifyPeer:     zabbixv1.ZabbixExportBooleanYes,
			SMTPAuthentication: zabbixv1.ZabbixSMTPAuthenticationPassword,
			Username:           "zabbix",
			PasswordFrom:       fz.SecretRef(testSecret, keyPassword),
			MessageTemplates: []zabbixv1.ZabbixMessageTemplate{
				{EventSource: "TRIGGERS", OperationMode: "RECOVERY", Subject: "Resolved", Message: "{EVENT.NAME}"},
			},
		},
	}
}

func setup(t *testing.T, objects ...client.Object) (*fz.Server, *ZabbixMediaTypeReconciler) {
	t.Helper()
	server := fz.NewServer().Register(kind, "passwd", "client_secret")
	kubeClient := fz.NewClient(t, &zabbixv1.ZabbixMediaType{}, controller.Watches, objects...)
	return server, &ZabbixMediaTypeReconciler{
		Client: kubeClient, Scheme: kubeClient.Scheme(), OperatorNamespace: fz.OperatorNamespace, NewCaller: server.NewCaller,
	}
}

func TestReconcileEmailMediaType(t *testing.T) {
	ctx := context.Background()
	server, reconciler := setup(t, emailMediaType(), fz.Secret(testSecret, map[string]string{keyPassword: testPassword}))
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "mediatype")
	want := zabbixobject.Object{
		"name": "Email", "type": "0", "status": "0", "maxsessions": "1", "maxattempts": "3", "attempt_interval": "10s",
		"provider": "0", "smtp_server": testServer, "smtp_port": "25", "smtp_security": "1", "smtp_verify_host": "0",
		"smtp_verify_peer": "1", "smtp_authentication": "1", "username": "zabbix", "passwd": testPassword,
		"message_format": "1",
		"message_templates": []any{
			zabbixobject.Object{"eventsource": "0", "recovery": "1", "subject": "Resolved", "message": "{EVENT.NAME}"},
		},
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 {
		t.Fatalf("create params %v differ in %v", created, diff)
	}
	for _, field := range []string{"script", "exec_path", "gsm_modem", "client_id"} {
		if _, ok := created[field]; ok {
			t.Fatalf("create params %v set %s of another type", created, field)
		}
	}
	mediaType := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixMediaType{})
	target := fz.Target(t, mediaType)
	status, _ := json.Marshal(mediaType.Status)
	if !target.Ready || target.SecretChecksum == "" || strings.Contains(string(status), testPassword) {
		t.Fatalf("got status %s, want ready with a secret checksum and without the password", status)
	}

	if err := fz.Reconcile(t, reconciler); err != nil || server.Writes() != 1 {
		t.Fatalf("second reconcile returned %v with %d writes, want no further write", err, server.Writes())
	}

	secret := fz.Secret(testSecret, map[string]string{keyPassword: "rotated"})
	if err := reconciler.Update(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	updates := server.Calls("mediatype.update")
	if len(updates) != 1 || updates[0].Params.([]any)[0].(map[string]any)["passwd"] != "rotated" {
		t.Fatalf("got updates %v, want the rotated password to be written", updates)
	}
}

func TestReconcileWebhookMediaType(t *testing.T) {
	server, reconciler := setup(t, &zabbixv1.ZabbixMediaType{
		ObjectMeta: fz.ObjectMeta(mediaTypeFinalizer),
		Spec: zabbixv1.ZabbixMediaTypeSpec{
			ZabbixSyncSpec: fz.SyncSpec(),
			Name:           "Webhook",
			Type:           zabbixv1.ZabbixMediaTypeWebhook,
			Script:         "return 'OK';",
			ShowEventMenu:  zabbixv1.ZabbixExportBooleanYes,
			EventMenuURL:   "https://example.com/{EVENT.ID}",
			EventMenuName:  "Ticket",
			Parameters:     []zabbixv1.ZabbixMediaTypeParameter{{Name: "url", Value: "https://example.com"}},
		},
	})
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "mediatype")
	want := zabbixobject.Object{
		"type": "4", "script": "return 'OK';", "timeout": "30s", "process_tags": "0", "show_event_menu": "1",
		"event_menu_url": "https://example.com/{EVENT.ID}", "event_menu_name": "Ticket",
		"parameters": []any{zabbixobject.Object{"name": "url", "value": "https://example.com"}},
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 || created["smtp_server"] != nil {
		t.Fatalf("create params %v differ in %v or set email properties", created, diff)
	}
}

func TestReconcileMediaTypeMissingSecret(t *testing.T) {
	server, reconciler := setup(t, emailMediaType())
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	mediaType := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixMediaType{})
	if server.Writes() != 0 || fz.ReadyReason(mediaType) != "DependencyNotReady" {
		t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(mediaType))
	}
}

func TestMediaTypeSecretWatch(t *testing.T) {
	_, reconciler := setup(t, emailMediaType())
	enqueue := zabbixobject.EnqueueSecretReferencing(reconciler.Client, controller.NewList, secretIndex, fz.OperatorNamespace)
	secret := fz.Secret(testSecret, nil)
	if requests := enqueue(context.Background(), secret); len(requests) != 1 || requests[0].Name != fz.ResourceName {
		t.Fatalf("Secret enqueued %v, want the media type", requests)
	}
	secret.Namespace = fz.InstanceNamespace
	if requests := enqueue(context.Background(), secret); len(requests) != 0 {
		t.Fatalf("Secret in another namespace enqueued %v, want none", requests)
	}
}
