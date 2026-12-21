package errors

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestErrorMethods(t *testing.T) {
	e := &Error{Id: "id", Code: 404, Detail: "missing", Status: "Not Found", Reason: "missing", Domain: "test"}
	if !strings.Contains(e.Error(), `"code":404`) || !strings.Contains(e.Error(), `"reason":"missing"`) {
		t.Fatalf("Error() = %q", e.Error())
	}
	if !e.Is(&Error{Code: 404, Reason: "missing", Domain: "test"}) {
		t.Fatal("Is should match code/reason/domain")
	}
	if e.Is(&Error{Code: 404, Reason: "other"}) {
		t.Fatal("Is should reject a different reason")
	}

	data, err := proto.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Error
	if err := proto.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Reason != "missing" || decoded.Domain != "test" || decoded.Code != 404 {
		t.Fatalf("unexpected decoded error: code=%d reason=%q domain=%q", decoded.Code, decoded.Reason, decoded.Domain)
	}
}

func TestMultiErrorMethods(t *testing.T) {
	m := &MultiError{}
	if m.HasErrors() {
		t.Fatal("empty MultiError should not have errors")
	}
	m.Append(&Error{Code: 400}, &Error{Code: 500})
	if !m.HasErrors() || len(m.Errors) != 2 {
		t.Fatalf("unexpected MultiError: %+v", m)
	}
	if !strings.Contains(m.Error(), `"code":400`) || !strings.Contains(m.Error(), `"code":500`) {
		t.Fatalf("MultiError Error() = %q", m.Error())
	}
}
