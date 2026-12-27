package pantech

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// assertNeverPrinted fails when any fmt verb prints secret.
func assertNeverPrinted(t *testing.T, secret string, values ...any) {
	t.Helper()
	for _, v := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			if s := fmt.Sprintf(verb, v); strings.Contains(s, secret) {
				t.Fatalf("%s printed the secret: %s", verb, s)
			}
		}
	}
}

func TestDatabaseGeneratedSecretsNeverPrint(t *testing.T) {
	const pw = "GeneratedPw7Kq2SECRET"
	const tok = "pdt_login_token_SECRET"
	rec := newRecorder(t,
		ok(`{"order_id":"ord_1","database_id":"db_1","admin_username":"dbadmin","status":"awaiting_payment","password_returned":true,"password":"`+pw+`"}`),
		ok(`{"operation_id":"op_1","resource_id":"db_1","status":"submitting","password_returned":true,"password":"`+pw+`"}`),
		ok(`{"resource_id":"db_2","status":"awaiting_payment","password_returned":true,"password":"`+pw+`"}`),
		ok(`{"login":"pantech_iam_abc","token":"`+tok+`","database_user":"app"}`),
	)
	c := newTestClientAt(t, rec.srv.URL)
	ctx := context.Background()

	order, err := c.Databases.Create(ctx, CreateDatabaseRequest{Name: "orders", Engine: "postgresql", Version: "18", PlanSlug: "db-s", ZoneID: "af-abj-1"})
	if err != nil || order.Password == nil || *order.Password != pw {
		t.Fatalf("order %v err %v", order, err)
	}
	assertNeverPrinted(t, pw, order, *order, struct{ O *DatabaseOrderAccepted }{order})

	reset, err := c.Databases.ResetPassword(ctx, "db_1")
	if err != nil || *reset.Password != pw {
		t.Fatalf("reset err %v", err)
	}
	assertNeverPrinted(t, pw, reset, *reset)

	replica, err := c.Databases.CreateReplica(ctx, "db_1", CreateDatabaseReplicaRequest{Name: "r1"})
	if err != nil || *replica.Password != pw {
		t.Fatalf("replica err %v", err)
	}
	assertNeverPrinted(t, pw, replica, *replica)

	login, err := c.Databases.CreateTemporaryLogin(ctx, "db_1", CreateDatabaseTemporaryLoginRequest{DatabaseUser: "app"})
	if err != nil || login.Token != tok || login.Login != "pantech_iam_abc" {
		t.Fatalf("login %v err %v", login, err)
	}
	assertNeverPrinted(t, tok, login, *login)
}

func TestDatabaseRequestPasswordsNeverPrint(t *testing.T) {
	const pw = "CallerChosenSECRETpw"
	assertNeverPrinted(t, pw,
		CreateDatabaseRequest{Name: "orders", Password: Ptr(pw)},
		&ChangeDatabasePasswordRequest{Password: pw},
		CreateDatabaseUserRequest{Username: "app", Password: pw},
	)
}

func TestCreatedFunctionKeyNeverPrints(t *testing.T) {
	const key = "pfk_function_key_SECRET"
	k := CreatedFunctionKey{FunctionKey: FunctionKey{ID: "fk_1", Name: "ci"}, Key: key}
	assertNeverPrinted(t, key, k, &k)
	if !strings.Contains(k.String(), "fk_1") {
		t.Fatalf("String lost the id: %s", k)
	}
}
