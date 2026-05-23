package xcode

import (
	"net/http"
	"testing"
)

func TestEdge_DefineDuplicatePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("duplicate define should panic")
		}
	}()
	define(500, http.StatusInternalServerError, "duplicate")
}

func TestEdge_ReservedRangeDefinePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("define in reserved range should panic")
		}
	}()
	define(800, http.StatusInternalServerError, "reserved")
}

func TestEdge_RegisterReservedCodePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Register with reserved code should panic")
		}
	}()
	Register(NewWithHTTPStatus(500, http.StatusInternalServerError, "reserved"))
}

func TestEdge_OverrideUndefinedPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Override undefined code should panic")
		}
	}()
	Override(7777, http.StatusInternalServerError, "undefined")
}

func TestEdge_OverrideForbiddenCodePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Override ForbiddenCode(0) should panic")
		}
	}()
	Override(0, http.StatusInternalServerError, "forbidden")
}

func TestEdge_RegisterForbiddenCodePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Register ForbiddenCode(0) should panic")
		}
	}()
	Register(&xCode{httpStatus: http.StatusInternalServerError, code: 0, message: "forbidden"})
}

func TestEdge_NewWithHTTPStatusForbiddenCodePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewWithHTTPStatus with ForbiddenCode(0) should panic")
		}
	}()
	NewWithHTTPStatus(0, http.StatusInternalServerError, "forbidden")
}

func TestEdge_NewWithMessageForbiddenCodePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewWithMessage with code 0 should panic")
		}
	}()
	NewWithMessage(0, "forbidden")
}

func TestEdge_AllCodesConsistency(t *testing.T) {
	codes := AllCodes()
	for _, c := range codes {
		found, ok := find(c.Code())
		if !ok {
			t.Fatalf("AllCodes contains code %d but find cannot locate it", c.Code())
		}
		if found.Code() != c.Code() {
			t.Fatalf("code mismatch: AllCodes has %d, find has %d", c.Code(), found.Code())
		}
	}
}
