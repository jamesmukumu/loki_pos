package models

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/crypt"
)

func TestPaymentConnectionAuditSnapshotExcludesCredentials(t *testing.T) {
	credentials := crypt.NewEncrypted(map[string]string{"consumer_secret": "private-secret"})
	connection := PaymentConnection{PaymentConnectionRef: 123, Provider: "mpesa-daraja", Credentials: &credentials}
	snapshot, err := json.Marshal(map[string]any{"before": connection, "after": connection, "credentials_changed": true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(snapshot), "private-secret") || strings.Contains(string(snapshot), "consumer_secret") {
		t.Fatal("payment connection audit snapshot exposed credentials")
	}
	if !strings.Contains(string(snapshot), `"payment_connection_ref":"123"`) || !strings.Contains(string(snapshot), `"credentials_changed":true`) {
		t.Fatal("payment connection audit snapshot lost its reference or credential-change indicator")
	}
}
